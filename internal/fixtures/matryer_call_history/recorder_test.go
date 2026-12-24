package mock_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/vektra/mockery/v3/internal/fixtures/matryer_call_history"
)

func TestRecordCalls(t *testing.T) {
	recorder := &MoqRecorder{}
	entry := mock.Entry{ID: 42}
	recorder.Record(entry)
	calls := recorder.RecordCalls()
	require.Len(t, calls, 1)
	require.Equal(t, entry, calls[0].Entry)
}

func TestWithResets(t *testing.T) {
	type resetter interface {
		ResetCalls()
		ResetRecordCalls()
	}
	recorder := &MoqRecorder{}
	require.Implements(t, (*resetter)(nil), recorder)
	recorder.Record(mock.Entry{ID: 42})
	recorder.ResetCalls()
	require.Empty(t, recorder.RecordCalls())

	var withoutResets any = &MoqRecorderWithoutResets{}
	_, ok := withoutResets.(interface{ ResetCalls() })
	require.False(t, ok)
	_, ok = withoutResets.(interface{ ResetRecordCalls() })
	require.False(t, ok)
}
