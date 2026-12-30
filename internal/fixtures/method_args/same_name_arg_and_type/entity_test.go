package same_name_arg_and_type

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type testStruct struct {
	interfaceA interfaceA
}

func (s *testStruct) ExecDoB() interfaceB {
	var in interfaceB = nil
	return s.interfaceA.DoB(in)
}

func (s *testStruct) ExecDoB0() interfaceB0 {
	var in interfaceB0 = nil
	return s.interfaceA.DoB0(in)
}

func (s *testStruct) ExecDoB0v2() interfaceB0 {
	var in interfaceB0 = nil
	return s.interfaceA.DoB0v2(in)
}

func Test(t *testing.T) {
	t.Run("ExecDoB", func(t *testing.T) {
		mockInterfaceB := newMockinterfaceB(t)
		mockInterfaceA := newMockinterfaceA(t)
		mockInterfaceA.On("DoB", mock.Anything).Return(mockInterfaceB)

		s := testStruct{
			interfaceA: mockInterfaceA,
		}
		res := s.ExecDoB()
		assert.Equal(t, mockInterfaceB, res)
	})
	t.Run("ExecDoB0", func(t *testing.T) {
		mockInterfaceB0 := newMockinterfaceB0(t)
		mockInterfaceA := newMockinterfaceA(t)
		mockInterfaceA.On("DoB0", mock.Anything).Return(mockInterfaceB0)

		s := testStruct{
			interfaceA: mockInterfaceA,
		}
		res := s.ExecDoB0()
		assert.Equal(t, mockInterfaceB0, res)
	})
	t.Run("ExecDoB0v2", func(t *testing.T) {
		mockInterfaceB0 := newMockinterfaceB0(t)
		mockInterfaceA := newMockinterfaceA(t)
		mockInterfaceA.On("DoB0v2", mock.Anything).Return(mockInterfaceB0)

		s := testStruct{
			interfaceA: mockInterfaceA,
		}
		res := s.ExecDoB0v2()
		assert.Equal(t, mockInterfaceB0, res)
	})
}

// The fields of the matryer call structs are public, so they keep their names
// when a parameter is renamed.
func TestMatryerFieldNames(t *testing.T) {
	c := &MoqinterfaceC{}
	_, _ = c.Return("a")
	_ = c.Pointer(&entity{name: "b"})
	_ = c.OtherArg(1, &entity{name: "c"})
	assert.Equal(t, "a", c.ReturnCalls()[0].Entity)
	assert.Equal(t, "b", c.PointerCalls()[0].Entity.name)
	assert.Equal(t, 1, c.OtherArgCalls()[0].Entity)
	assert.Equal(t, "c", c.OtherArgCalls()[0].Other.name)

	d := &MoqinterfaceD[[]int, int]{}
	_, _ = d.Return("d")
	assert.Equal(t, "d", d.ReturnCalls()[0].Item)

	// This one already had a number before the types inside of another type
	// were checked.
	a := &MoqinterfaceA{}
	a.DoB(nil)
	assert.Nil(t, a.DoBCalls()[0].InterfaceB1)
}
