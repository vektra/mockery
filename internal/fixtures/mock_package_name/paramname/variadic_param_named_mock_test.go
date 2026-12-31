package paramname

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVariadicParamNamedMock(t *testing.T) {
	errBoom := errors.New("boom")

	m := NewMockVariadicParamNamedMock(t)
	m.EXPECT().Variadic("a", 1, 2).Return(errBoom)

	assert.ErrorIs(t, m.Variadic("a", 1, 2), errBoom)
}

func TestVariadicParamNamedMockRolledVariadic(t *testing.T) {
	errBoom := errors.New("boom")

	m := NewMockVariadicParamNamedMockRolledVariadic(t)
	m.EXPECT().Variadic("a", []int{1, 2}).Return(errBoom)
	m.EXPECT().Variadic("b").Return(nil)

	assert.ErrorIs(t, m.Variadic("a", 1, 2), errBoom)
	assert.NoError(t, m.Variadic("b"))
}
