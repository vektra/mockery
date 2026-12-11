package constructorname

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCustomConstructorName(t *testing.T) {
	store := MakeStore[string](t)
	store.EXPECT().Get().Return("item").Once()
	assert.Equal(t, "item", store.Get())
}
