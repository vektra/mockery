package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStartCPUProfile(t *testing.T) {
	profilePath := filepath.Join(t.TempDir(), "cpu.prof")

	stop, err := startCPUProfile(profilePath)
	require.NoError(t, err)
	require.NoError(t, stop())

	info, err := os.Stat(profilePath)
	require.NoError(t, err)
	assert.Greater(t, info.Size(), int64(0))
}

func TestStartCPUProfileBadPath(t *testing.T) {
	profilePath := filepath.Join(t.TempDir(), "does-not-exist", "cpu.prof")

	_, err := startCPUProfile(profilePath)
	assert.Error(t, err)
}

func TestStartMemProfile(t *testing.T) {
	profilePath := filepath.Join(t.TempDir(), "mem.prof")

	stop, err := startMemProfile(profilePath)
	require.NoError(t, err)
	require.NoError(t, stop())

	info, err := os.Stat(profilePath)
	require.NoError(t, err)
	assert.Greater(t, info.Size(), int64(0))
}

func TestStartMemProfileBadPath(t *testing.T) {
	profilePath := filepath.Join(t.TempDir(), "does-not-exist", "mem.prof")

	_, err := startMemProfile(profilePath)
	assert.Error(t, err)
}

func TestRunExistingOutput(t *testing.T) {
	for _, tt := range []struct {
		name     string
		options  string
		wantErr  bool
		preserve bool
	}{
		{name: "overwrite by default"},
		{name: "fail by default when overwrite is disabled", options: "force-file-write: false", wantErr: true, preserve: true},
		{name: "skip and keep generating", options: "force-file-write: false\nskip-existing-files: true", preserve: true},
		{name: "skip takes precedence over overwrite", options: "skip-existing-files: true", preserve: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/mocks\n"), 0o600))
			cfg := filepath.Join(dir, "mockery.yaml")
			existing := filepath.Join(dir, "mock_Interface1.go")
			newFile := filepath.Join(dir, "mock_Interface2.go")
			const handEdited = "package mocks\n// Hand-edited mock.\n"
			require.NoError(t, os.WriteFile(existing, []byte(handEdited), 0o600))
			require.NoError(t, os.WriteFile(cfg, fmt.Appendf(nil, `
dir: %q
filename: 'mock_{{.InterfaceName}}.go'
pkgname: mocks
formatter: noop
%s
packages:
  github.com/vektra/mockery/v3/internal/fixtures/type_alias:
    interfaces:
      Interface1:
      Interface2:
`, filepath.ToSlash(dir), tt.options), 0o600))
			flags := pflag.NewFlagSet("mockery", pflag.ContinueOnError)
			flags.String("config", "", "")
			require.NoError(t, flags.Set("config", cfg))
			app, err := GetRootApp(context.Background(), flags)
			require.NoError(t, err)
			if tt.wantErr {
				require.ErrorContains(t, app.Run(), "outfile exists")
			} else {
				require.NoError(t, app.Run())
				generated, err := os.ReadFile(newFile)
				require.NoError(t, err)
				assert.Contains(t, string(generated), "type MockInterface2 struct")
			}
			contents, err := os.ReadFile(existing)
			require.NoError(t, err)
			if tt.preserve {
				assert.Equal(t, handEdited, string(contents))
			} else {
				assert.Contains(t, string(contents), "type MockInterface1 struct")
			}
		})
	}
}

func TestWriteFileExclusive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mock.go")
	require.NoError(t, writeFile(path, []byte("first writer"), true))
	require.ErrorIs(t, writeFile(path, []byte("second writer"), true), os.ErrExist)
	contents, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "first writer", string(contents))
}
