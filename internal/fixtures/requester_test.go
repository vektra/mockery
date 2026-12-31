package test

import (
	"fmt"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	mock "github.com/stretchr/testify/mock"
	"go.uber.org/mock/gomock"
)

func TestRequesterMock(t *testing.T) {
	m := NewMockRequester(t)
	m.EXPECT().Get("foo").Return("bar", nil).Once()
	retString, err := m.Get("foo")
	assert.NoError(t, err)
	assert.Equal(t, "bar", retString)
}

func TestRequesterMockRunAndReturn(t *testing.T) {
	m := NewMockRequester(t)
	m.EXPECT().Get(mock.Anything).RunAndReturn(func(path string) (string, error) {
		return path + " world", nil
	})
	retString, err := m.Get("hello")
	assert.NoError(t, err)
	assert.Equal(t, "hello world", retString)
}

func TestRequesterMockRun(t *testing.T) {
	m := NewMockRequester(t)
	var calledPath string
	m.EXPECT().Get(mock.Anything).Run(func(path string) {
		calledPath = path
	}).Return("", nil)
	retString, err := m.Get("hello")
	assert.NoError(t, err)
	assert.Empty(t, retString)
	assert.Equal(t, "hello", calledPath)
}

//nolint:errcheck
func TestRequesterMockTestifyEmbed(t *testing.T) {
	m := NewMockRequester(t)
	m.EXPECT().Get(mock.Anything).Return("", nil).Twice()
	m.Get("hello")
	m.Get("world")
	assert.Len(t, m.Mock.Calls, 2)
}

func TestRequesterMoq(t *testing.T) {
	m := &MoqRequester{
		GetFunc: func(path string) (string, error) {
			fmt.Printf("Go path: %s\n", path)
			return path + "/foo", nil
		},
	}
	result, err := m.Get("/path")
	assert.NoError(t, err)
	assert.Equal(t, "/path/foo", result)
}

func TestRequesterMatryerStub(t *testing.T) {
	m := &StubMatyerRequester{}
	// The returned values should be the zero-values even though a GetFunc was
	// not defined. If stub-impl is not true, this should panic.
	str, err := m.Get("foo")
	assert.Empty(t, str)
	assert.Equal(t, nil, err)
}

func TestRequesterGenericsMoq(t *testing.T) {
	m := &MoqRequesterGenerics[any, string, int, GetInt, io.Writer, GetGeneric[int], int, int]{
		GenericArgumentsFunc: func(_ any, s string) (int, GetInt) {
			return len(s), nil
		},
	}
	n, _ := m.GenericArguments(nil, "foo")
	assert.Equal(t, 3, n)
	assert.Len(t, m.GenericArgumentsCalls(), 1)
}

func TestRequesterGoMock(t *testing.T) {
	ctrl := gomock.NewController(t)
	m := NewGoMockRequester(ctrl)
	m.EXPECT().Get("foo").Return("bar", nil).Times(1)
	retString, err := m.Get("foo")
	assert.NoError(t, err)
	assert.Equal(t, "bar", retString)
}

func TestRequesterGoMockUntyped(t *testing.T) {
	m := NewGoMockRequesterUntyped(gomock.NewController(t))
	// The explicit type asserts that `typed: False` yields a plain *gomock.Call.
	var call *gomock.Call = m.EXPECT().Get(gomock.Any())
	call.Return("bar", nil)
	retString, err := m.Get("foo")
	assert.NoError(t, err)
	assert.Equal(t, "bar", retString)
}

func TestRequesterVariadicGoMock(t *testing.T) {
	m := NewGoMockRequesterVariadic(gomock.NewController(t))
	m.EXPECT().Sprintf("%s-%d", "a", 1).DoAndReturn(func(format string, a ...interface{}) string {
		return fmt.Sprintf(format, a...)
	})
	assert.Equal(t, "a-1", m.Sprintf("%s-%d", "a", 1))
}
