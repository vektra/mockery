package test

// PointerConstraint has a single type parameter constrained to a pointer
// type. The trailing comma is required so that `[T *int]` is not parsed as an
// array length.
type PointerConstraint[T *int,] interface {
	Get() T
	Set(v T)
}
