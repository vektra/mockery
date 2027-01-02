package template

import (
	"go/types"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNillableUnsafePointer(t *testing.T) {
	assert.True(t, Var{typ: types.Typ[types.UnsafePointer]}.Nillable())
	assert.False(t, Var{typ: types.Typ[types.Uintptr]}.Nillable())
}

func TestVarNameForTypeUnsafePointer(t *testing.T) {
	unsafePtr := types.Typ[types.UnsafePointer]
	intType := types.Typ[types.Int]
	stringType := types.Typ[types.String]

	tests := []struct {
		name string
		typ  types.Type
		want string
	}{
		{
			name: "slice of unsafe.Pointer",
			typ:  types.NewSlice(unsafePtr),
			want: "unsafePointers",
		},
		{
			name: "array of unsafe.Pointer",
			typ:  types.NewArray(unsafePtr, 2),
			want: "unsafePointers",
		},
		{
			name: "map with unsafe.Pointer value",
			typ:  types.NewMap(stringType, unsafePtr),
			want: "stringToUnsafePointer",
		},
		{
			name: "map with unsafe.Pointer key",
			typ:  types.NewMap(unsafePtr, intType),
			want: "unsafePointerToInt",
		},
		{
			name: "chan of unsafe.Pointer",
			typ:  types.NewChan(types.SendRecv, unsafePtr),
			want: "unsafePointerCh",
		},
		{
			name: "send-only chan of unsafe.Pointer",
			typ:  types.NewChan(types.SendOnly, unsafePtr),
			want: "unsafePointerCh",
		},
		{
			name: "recv-only chan of unsafe.Pointer",
			typ:  types.NewChan(types.RecvOnly, unsafePtr),
			want: "unsafePointerCh",
		},
		{
			name: "nested map of unsafe.Pointer to unsafe.Pointer",
			typ:  types.NewMap(unsafePtr, unsafePtr),
			want: "unsafePointerToUnsafePointer",
		},
		{
			name: "slice of int unchanged",
			typ:  types.NewSlice(intType),
			want: "ints",
		},
		{
			name: "top-level unsafe.Pointer unchanged",
			typ:  unsafePtr,
			want: "v",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, varNameForType(tt.typ))
		})
	}
}

func TestNillableArray(t *testing.T) {
	byteType := types.Typ[types.Byte]
	ptrType := types.NewPointer(types.Typ[types.Int])
	namedArr := types.NewNamed(
		types.NewTypeName(0, nil, "Hash", nil),
		types.NewArray(byteType, 32),
		nil,
	)

	assert.False(t, Var{typ: types.NewArray(byteType, 4)}.Nillable())
	assert.False(t, Var{typ: types.NewArray(ptrType, 2)}.Nillable())
	assert.False(t, Var{typ: namedArr}.Nillable())
	assert.True(t, Var{typ: types.NewSlice(byteType)}.Nillable())
}
