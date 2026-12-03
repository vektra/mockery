package test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTestifyReturnVarParamNames(t *testing.T) {
	m := NewMockReturnVarParamNames(t)
	m.EXPECT().Lerp(1.0, 3.0, 0.5).Return(2.0)
	m.EXPECT().Swap("a", "b").RunAndReturn(func(r0, r1 string) (string, string) {
		return r1, r0
	})
	errCheck := errors.New("bad")
	m.EXPECT().Check(7).RunAndReturn(func(r1 int) (bool, error) {
		return r1 > 5, errCheck
	})

	assert.Equal(t, 2.0, m.Lerp(1.0, 3.0, 0.5))
	x, y := m.Swap("a", "b")
	assert.Equal(t, "b", x)
	assert.Equal(t, "a", y)
	ok, err := m.Check(7)
	assert.True(t, ok)
	assert.ErrorIs(t, err, errCheck)
}
