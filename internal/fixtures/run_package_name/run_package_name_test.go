package runpackagename

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vektra/mockery/v3/internal/fixtures/run_package_name/run"
)

func TestRunWithPackageNamedRun(t *testing.T) {
	var got []run.Value

	m := NewMockUsesRunPackage(t)
	m.EXPECT().Single(run.Value{}).Run(func(v run.Value) {
		got = append(got, v)
	})
	m.EXPECT().Variadic(run.Value{}, run.Value{}).Run(func(v run.Value, rest ...run.Value) {
		got = append(got, v)
		got = append(got, rest...)
	})
	m.Single(run.Value{})
	m.Variadic(run.Value{}, run.Value{})
	assert.Len(t, got, 3)

	got = nil
	rolled := NewMockUsesRunPackageRolledVariadic(t)
	rolled.EXPECT().Variadic(run.Value{}, []run.Value{{}}).Run(func(v run.Value, rest ...run.Value) {
		got = append(got, v)
		got = append(got, rest...)
	})
	rolled.Variadic(run.Value{}, run.Value{})
	assert.Len(t, got, 2)
}
