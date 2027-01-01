package gomock_reflect_arg

// ReflectArg has parameters that would shadow the reflect package in the
// generated gomock recorder methods.
type ReflectArg interface {
	Get(reflect string, n int) error
	First(reflect string, values ...int) error
	Last(n int, reflect ...string) error
	Only(reflect ...string) error
}
