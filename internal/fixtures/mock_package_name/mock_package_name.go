package mockpackagename

import (
	testifymock "github.com/stretchr/testify/mock"
	"github.com/vektra/mockery/v3/internal/fixtures/mock_package_name/mock"
)

// UsesMockPackage refers to packages named "mock" and has a parameter named
// "mock". The testify template refers to testify's package as "mock", so the
// generated mocks must not let any of these collide with it.
type UsesMockPackage interface {
	Get(v mock.Value) mock.Value
	Assert(t testifymock.TestingT) bool
	Variadic(mock string, rest ...int) error
}
