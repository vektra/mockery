package runpackagename

import "github.com/vektra/mockery/v3/internal/fixtures/run_package_name/run"

// UsesRunPackage has methods that take a type from a package named "run".
// The generated mocks must not name the parameter of the Run method "run".
type UsesRunPackage interface {
	Single(v run.Value)
	Variadic(v run.Value, rest ...run.Value)
}
