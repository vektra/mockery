package test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTestifyPointerConstraint(t *testing.T) {
	n := 1
	m := NewMockPointerConstraint[*int](t)
	m.EXPECT().Set(&n).Return()
	m.EXPECT().Get().Return(&n)

	m.Set(&n)
	assert.Same(t, &n, m.Get())
}

func TestMatryerPointerConstraint(t *testing.T) {
	n := 1
	m := &MoqPointerConstraint[*int]{
		GetFunc: func() *int { return &n },
		SetFunc: func(v *int) {},
	}

	m.Set(&n)
	assert.Same(t, &n, m.Get())
	assert.Len(t, m.SetCalls(), 1)
}
