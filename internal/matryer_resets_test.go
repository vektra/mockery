package internal

import (
	"bytes"
	"fmt"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/vektra/mockery/v3/template"
	"golang.org/x/tools/go/packages"
)

func TestMatryerWithResets(t *testing.T) {
	for _, tt := range []struct {
		fileResets      bool
		interfaceResets []bool
	}{
		{fileResets: false, interfaceResets: []bool{true, false}},
		{fileResets: true, interfaceResets: []bool{false, true}},
		{fileResets: true, interfaceResets: []bool{true, true}},
		{fileResets: false, interfaceResets: []bool{false, false}},
	} {
		t.Run(fmt.Sprintf("file %t interfaces %v", tt.fileResets, tt.interfaceResets), func(t *testing.T) {
			sourcePkg := types.NewPackage("example.com/source", "source")
			registry, err := template.NewRegistry(&packages.Package{Name: "source", PkgPath: sourcePkg.Path(), Types: sourcePkg}, sourcePkg.Path(), true)
			require.NoError(t, err)

			interfaces := make(template.Interfaces, len(tt.interfaceResets))
			for i, resets := range tt.interfaceResets {
				name := []string{"First", "Second"}[i]
				interfaces[i] = template.Interface{
					Name:         name,
					StructName:   name + "Mock",
					Methods:      []template.Method{{Name: "Get", Scope: registry.MethodScope()}},
					TemplateData: template.TemplateData{"with-resets": resets},
				}
			}
			tmpl, err := template.New(templateMatryer, "matryer")
			require.NoError(t, err)
			var output bytes.Buffer
			require.NoError(t, tmpl.Execute(&output, template.Data{
				PkgName:      "source",
				Registry:     registry,
				TemplateData: template.TemplateData{"with-resets": tt.fileResets},
				Interfaces:   interfaces,
			}))

			_, err = parser.ParseFile(token.NewFileSet(), "mocks.go", output.Bytes(), parser.SkipObjectResolution)
			require.NoError(t, err, output.String())
			for i, resets := range tt.interfaceResets {
				receiver := "func (mock *" + interfaces[i].StructName + ") "
				require.Equal(t, resets, strings.Contains(output.String(), receiver+"ResetCalls()"), output.String())
				require.Equal(t, resets, strings.Contains(output.String(), receiver+"ResetGetCalls()"), output.String())
			}
		})
	}
}
