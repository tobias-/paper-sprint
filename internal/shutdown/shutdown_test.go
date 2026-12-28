package shutdown

import (
	"context"
	"testing"
)

func TestRunPreservesExitCodeAndReleasesContext(t *testing.T) {
	var command context.Context
	code := Run(func(ctx context.Context) int {
		command = ctx
		if ctx.Err() != nil {
			t.Fatal(ctx.Err())
		}
		return 2
	})
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if command.Err() != context.Canceled {
		t.Fatal("command context still active")
	}
}
