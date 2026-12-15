package constructorname

type Store[T any] interface {
	Get() T
}
