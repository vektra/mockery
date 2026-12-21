package mockpackagename

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	testifymock "github.com/stretchr/testify/mock"
	"github.com/vektra/mockery/v3/internal/fixtures/mock_package_name/mock"
)

func TestUsesMockPackage(t *testing.T) {
	errBoom := errors.New("boom")

	m := NewMockUsesMockPackage(t)
	m.EXPECT().Get(mock.Value{}).Return(mock.Value{})
	m.EXPECT().Assert(testifymock.Anything).Return(true)
	m.EXPECT().Variadic("a", 1, 2).Return(errBoom)

	assert.Equal(t, mock.Value{}, m.Get(mock.Value{}))
	assert.True(t, m.Assert(t))
	assert.ErrorIs(t, m.Variadic("a", 1, 2), errBoom)
}

func TestUsesMockPackageRolledVariadic(t *testing.T) {
	errBoom := errors.New("boom")

	m := NewMockUsesMockPackageRolledVariadic(t)
	m.EXPECT().Variadic("a", []int{1, 2}).Return(errBoom)
	m.EXPECT().Variadic("b").Return(nil)

	assert.ErrorIs(t, m.Variadic("a", 1, 2), errBoom)
	assert.NoError(t, m.Variadic("b"))
}
