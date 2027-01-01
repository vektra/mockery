package gomock_reflect_arg

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestReflectArg(t *testing.T) {
	m := NewGoMockReflectArg(gomock.NewController(t))
	m.EXPECT().Get("foo", 1).Return(nil)
	m.EXPECT().First("foo", 1, 2).Return(nil)
	m.EXPECT().Last(1, "foo", "bar").Return(nil)
	m.EXPECT().Only("foo", "bar").Return(nil)

	assert.NoError(t, m.Get("foo", 1))
	assert.NoError(t, m.First("foo", 1, 2))
	assert.NoError(t, m.Last(1, "foo", "bar"))
	assert.NoError(t, m.Only("foo", "bar"))
}
