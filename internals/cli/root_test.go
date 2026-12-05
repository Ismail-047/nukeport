package cli

import (
	"testing"

	"github.com/ixismail/nukeport/internals/nuker"
)

func TestExitCode(t *testing.T) {
	tests := []struct {
		result nuker.Result
		want   int
	}{
		{nuker.Killed, ExitKilled},
		{nuker.Failed, ExitFailed},
		{nuker.NotFound, ExitNotFound},
		{nuker.Cancelled, ExitCancelled},
	}

	for _, tt := range tests {
		if got := exitCode(tt.result); got != tt.want {
			t.Errorf("exitCode(%v) = %d, want %d", tt.result, got, tt.want)
		}
	}
}
