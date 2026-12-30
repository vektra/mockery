package template

import (
	"context"
	"fmt"
	"go/types"
	"maps"

	"github.com/rs/zerolog"
	"github.com/vektra/mockery/v3/config"
	"github.com/vektra/mockery/v3/internal/stackerr"
	"golang.org/x/tools/go/packages"
)

// MethodScope is the sub-registry for allocating variables present in
// the method scope.
//
// It should be created using a registry instance.
type MethodScope struct {
	// registry is a pointer to the file-global registry that contains a list
	// of all imports.
	registry *Registry
	pkgPath  string

	vars       []*Var
	conflicted map[string]bool
	// visibleNames contains a collection of all names visible to this lexical
	// scope. This includes import qualifiers, type names etc. This is used to prevent naming
	// collisions.
	visibleNames map[string]any
	// shadowedTypes contains the unqualified names of the types that a variable
	// would shadow. They are kept apart from visibleNames, because they only
	// matter for the name of a variable and not for Var.FieldName.
	shadowedTypes map[string]any
}

func NewMethodScope(r *Registry) *MethodScope {
	m := &MethodScope{
		registry:      r,
		vars:          []*Var{},
		conflicted:    map[string]bool{},
		visibleNames:  map[string]any{},
		shadowedTypes: map[string]any{},
	}
	for key := range r.importQualifiers {
		m.AddName(key)
	}
	return m
}

// ResolveVariableNameCollisions modifies argument names if they are found to
// collide with any other names visible to the scope.
//
// This method is not meant to be used directly by templates.
func (m *MethodScope) ResolveVariableNameCollisions(ctx context.Context) {
	log := zerolog.Ctx(ctx)
	fieldNames := maps.Clone(m.visibleNames)
	for _, v := range m.vars {
		v.fieldName = suggestName(v.fieldName, fieldNames)
		fieldNames[v.fieldName] = nil

		varLog := log.With().Str("variable-name", v.Name).Logger()
		newName := m.SuggestName(v.Name)
		if newName != v.Name {
			varLog.Debug().Str("new-name", newName).Msg("variable was found to conflict with previously allocated name. Giving new name.")
		}
		v.Name = newName
		m.AddName(v.Name)
	}
}

// SuggestName creates a new variable name in the lexical scope of the method.
// It ensures the returned name does not conflict with any other name visible
// to the scope. This method does _not_ register the returned name suggestion
// in the scope, which must separately be done by `MethodScope.AddName`.
func (m *MethodScope) SuggestName(prefix string) string {
	return suggestName(prefix, m.visibleNames, m.shadowedTypes)
}

// suggestName returns prefix, followed by a number if the name is already in
// one of the taken sets.
func suggestName(prefix string, taken ...map[string]any) string {
	suggestion := prefix
	for i := 1; nameExists(suggestion, taken...); i++ {
		suggestion = fmt.Sprintf("%s%d", prefix, i)
	}
	return suggestion
}

func nameExists(name string, taken ...map[string]any) bool {
	for _, names := range taken {
		if _, exists := names[name]; exists {
			return true
		}
	}
	return false
}

// AllocateName creates a new variable name in the lexical scope of the method.
// The name is guaranteed to not collide with any other existing names at the time
// of the call. It automatically allocates the name to the current scope. Returned
// is the name post collision resolution.
func (m *MethodScope) AllocateName(prefix string) string {
	suggestion := m.SuggestName(prefix)
	m.AddName(suggestion)
	return suggestion
}

// AllocateNames allocates n names in the lexical scope of the method, one
// for each index i in [0, n). Each name is AllocateName(prefix + i), so for
// prefix "r" it returns r0, r1, ... unless one of those is already taken.
func (m *MethodScope) AllocateNames(prefix string, n int) []string {
	names := make([]string, n)
	for i := range names {
		names[i] = m.AllocateName(fmt.Sprintf("%s%d", prefix, i))
	}
	return names
}

// fakePackage is used during type replacements (the replace-type parameter).
// We don't want to call `packages.Load` in order to obtain a real `*packages.Package`
// object, so we instead can create a mock implementation and provide the necessary
// values (obtained from `replace-type`).
type fakePackage struct {
	name string
	path string
}

func (f fakePackage) Name() string {
	return f.name
}

func (f fakePackage) Path() string {
	return f.path
}

var _ TypesPackage = fakePackage{}

// AddVar allocates a variable instance and adds it to the method scope.
//
// Variables names are generated if required and are ensured to be
// without conflict with other variables and imported packages. It also
// adds the relevant imports to the registry for each added variable.
//
// This method is not meant to be used directly by templates.
func (m *MethodScope) AddVar(ctx context.Context, vr *types.Var, prefix string, replacement *config.ReplaceType) (*Var, error) {
	var (
		imports map[string]*Package = map[string]*Package{}
		v       Var
	)

	log := zerolog.Ctx(ctx)

	if replacement != nil {
		newLogger := log.With().
			Str("replace-pkg-path", replacement.PkgPath).
			Str("replace-type-name", replacement.TypeName).Logger()
		log = &newLogger
		ctx = log.WithContext(ctx)
		log.Debug().Msg("working with replacement")

		// Type replacements are really tricky. Mockery needs to correctly
		// gather type information from the package specified in the replacement.
		// This basically means that we need to call packages.Load to satisfy this requirement,
		// then find the type name in the replacement.
		//
		// NOTE: This section WILL be slow, because `packages.Load` is slow. Future
		// enhancement will be to find a way to either cache these calls, batch
		// them together for all replace-type instances, or find a way to avoid
		// this altogether.
		var conf packages.Config
		conf.Mode = packages.NeedTypes |
			packages.NeedTypesSizes |
			packages.NeedSyntax |
			packages.NeedTypesInfo |
			packages.NeedImports |
			packages.NeedName |
			packages.NeedFiles |
			packages.NeedCompiledGoFiles
		pkgs, err := packages.Load(&conf, replacement.PkgPath)
		if err != nil {
			log.Err(err).Msg("couldn't load package")
			return nil, stackerr.NewStackErr(err)
		}
		var object types.Object
		var objectPkg *packages.Package
		for _, pkg := range pkgs {
			object = pkg.Types.Scope().Lookup(replacement.TypeName)
			if object != nil {
				objectPkg = pkg
				break
			}
		}
		if object == nil {
			log.Error().Msg("type-name was not found in the referenced package")
			return nil, stackerr.NewStackErr(fmt.Errorf("type does not exist in referenced package"))
		}

		m.addImport(
			ctx,
			objectPkg.Types,
			imports,
		)

		// Check to see if the original type is a pointer. If so, the replacement type
		// should also be a pointer. At some point we may want to provide configuration
		// overrides for this behavior, but this auto-detection should be good enough
		// for now.
		objectType := object.Type()
		switch vr.Type().(type) {
		case *types.Pointer:
			objectType = types.NewPointer(objectType)
		}

		v = Var{
			vr:      vr,
			typ:     objectType,
			imports: imports,
			pkgPath: m.pkgPath,
		}
	} else {
		imports = m.populateImports(ctx, vr.Type())
		v = Var{
			vr:      vr,
			typ:     vr.Type(),
			imports: imports,
			pkgPath: m.pkgPath,
		}
		m.AddName(v.TypeString())
	}
	name := varName(vr, prefix)
	v.Name = m.SuggestName(name)
	v.fieldName = suggestName(name, m.visibleNames)
	m.vars = append(m.vars, &v)
	return &v, nil
}

// AddName records name as visible in the current scope. This method does not check
// for naming collisions, and consequently will not modify the given name in any
// way. It's recommended that you first check MethodScope.NameExists to determine
// if the name has any collisions, or use MethodScope.AllocateName.
func (m *MethodScope) AddName(name string) {
	m.visibleNames[name] = nil
}

// NameExists returns whether or not the name is currently visible in the scope.
func (m *MethodScope) NameExists(name string) bool {
	return nameExists(name, m.visibleNames, m.shadowedTypes)
}

// AddTypeName records the name of a type that is rendered without a package
// qualifier. No variable gets this name, but Var.FieldName can still use it.
//
// This method is not meant to be used directly by templates.
func (m *MethodScope) AddTypeName(name string) {
	m.shadowedTypes[name] = nil
}

func (m *MethodScope) addImport(ctx context.Context, pkg TypesPackage, imports map[string]*Package) {
	imprt := m.registry.addImport(ctx, pkg)
	imports[pkg.Path()] = imprt
	m.AddName(imprt.Qualifier())
}

func (m *MethodScope) populateImportNamedType(
	ctx context.Context,
	t interface {
		Obj() *types.TypeName
		TypeArgs() *types.TypeList
	},
	imports map[string]*Package,
) {
	log := zerolog.Ctx(ctx)
	if pkg := t.Obj().Pkg(); pkg != nil {
		log.Debug().Str("method", "populateImportNamedType").Str("pkg-path", pkg.Path()).Msg("adding import from var")
		m.addImport(ctx, pkg, imports)
	}
	// A type that is rendered without a package qualifier can be shadowed by a
	// parameter with the same name.
	if pkg := t.Obj().Pkg(); pkg == nil || imports[pkg.Path()].Qualifier() == "" {
		m.AddTypeName(t.Obj().Name())
	}
	// The imports of a Type with a TypeList must be added to the imports list
	// For example: Foo[otherpackage.Bar] , must have otherpackage imported
	if targs := t.TypeArgs(); targs != nil {
		for i := 0; i < targs.Len(); i++ {
			m.populateImportsHelper(ctx, targs.At(i), imports)
		}
	}
}

func (m *MethodScope) populateImports(ctx context.Context, t types.Type) map[string]*Package {
	imports := map[string]*Package{}
	m.populateImportsHelper(ctx, t, imports)
	return imports
}

// populateImportsHelper extracts all the package imports for a given type
// recursively. The imported packages by a single type can be more than
// one (ex: map[a.Type]b.Type).
//
// Returned are the imports that were added for the given type.
func (m *MethodScope) populateImportsHelper(ctx context.Context, t types.Type, imports map[string]*Package) {
	log := zerolog.Ctx(ctx).With().
		Str("type-str", t.String()).Logger()
	switch t := t.(type) {
	case *types.Named:
		m.populateImportNamedType(ctx, t, imports)
	case *types.Alias:
		m.populateImportNamedType(ctx, t, imports)
	case *types.Array:
		m.populateImportsHelper(ctx, t.Elem(), imports)

	case *types.Slice:
		m.populateImportsHelper(ctx, t.Elem(), imports)

	case *types.Signature:
		for i := 0; i < t.Params().Len(); i++ {
			m.populateImportsHelper(ctx, t.Params().At(i).Type(), imports)
		}
		for i := 0; i < t.Results().Len(); i++ {
			m.populateImportsHelper(ctx, t.Results().At(i).Type(), imports)
		}

	case *types.Map:
		m.populateImportsHelper(ctx, t.Key(), imports)
		m.populateImportsHelper(ctx, t.Elem(), imports)

	case *types.Chan:
		m.populateImportsHelper(ctx, t.Elem(), imports)

	case *types.Pointer:
		m.populateImportsHelper(ctx, t.Elem(), imports)

	case *types.Struct: // anonymous struct
		for i := 0; i < t.NumFields(); i++ {
			m.populateImportsHelper(ctx, t.Field(i).Type(), imports)
		}

	case *types.Union:
		log.Debug().Int("len", t.Len()).Msg("found union")
		for i := 0; i < t.Len(); i++ {
			term := t.Term(i)
			m.populateImportsHelper(ctx, term.Type(), imports)
		}
	case *types.Interface: // anonymous interface
		log.Debug().
			Int("num-methods", t.NumMethods()).
			Int("num-explicit-methods", t.NumExplicitMethods()).
			Int("num-embeddeds", t.NumEmbeddeds()).
			Msg("found interface")
		for i := 0; i < t.NumExplicitMethods(); i++ {
			log.Debug().Msg("populating import from explicit method")
			m.populateImportsHelper(ctx, t.ExplicitMethod(i).Type(), imports)
		}
		for i := 0; i < t.NumEmbeddeds(); i++ {
			log.Debug().Msg("populating import form embedded type")
			m.populateImportsHelper(ctx, t.EmbeddedType(i), imports)
		}
	case *types.Basic:
		if t.Kind() == types.UnsafePointer {
			m.addImport(ctx, types.Unsafe, imports)
		} else {
			m.AddTypeName(t.Name())
		}
	default:
		log.Debug().Str("real-type", fmt.Sprintf("%T", t)).Msg("unable to determine type of object")
	}
}
