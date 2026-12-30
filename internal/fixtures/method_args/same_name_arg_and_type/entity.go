package same_name_arg_and_type

type (
	interfaceA interface {
		// SomeMethod - contains args with the same names of the type and arg
		DoB(interfaceB interfaceB) interfaceB
		DoB0(interfaceB interfaceB0) interfaceB0
		DoB0v2(interfaceB0 interfaceB0) interfaceB0
	}

	interfaceB interface {
		GetData() int
	}

	interfaceB0 interface {
		DoB0(interfaceB0 interfaceB0) interfaceB0
	}

	// interfaceC has args with the same name as a type that is only a part of
	// the arg's own type, or of another arg's type.
	interfaceC interface {
		Pointer(entity *entity) error
		Slice(entity []entity) []entity
		Map(entity map[string]entity) error
		Builtin(string []string) error //nolint:predeclared // the clash is what's being tested
		OtherArg(entity int, other *entity) error
		Return(entity string) (*entity, error)
	}

	// interfaceD has args with the same name as one of its type parameters. The
	// type parameters have to keep their names, also the ones used in
	// another one's constraint.
	interfaceD[S ~[]item, item any] interface {
		Slice(item []item) error
		Return(item string) (*item, error)
		OtherType(item int) S
	}

	entity struct{ name string }
)
