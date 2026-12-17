package paramname

// VariadicParamNamedMock has a parameter named "mock", the name the testify
// template uses for testify's package. Nothing else in this package imports a
// package named "mock", so the parameter keeps its name and shadows the
// package inside the generated method.
type VariadicParamNamedMock interface {
	Variadic(mock string, rest ...int) error
}
