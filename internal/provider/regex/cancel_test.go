package regex

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestRunOpReturnsPromptlyWhenCancelled(t *testing.T) {
	run(t, opMatch, "a", "a", "") // compile outside the timed section
	input := strings.Repeat("user=alice@example.com id=12345 role=admin; ", 200_000)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	time.AfterFunc(50*time.Millisecond, cancel)
	start := time.Now()
	_, err := runOp(ctx, opReplace, `(\w+)@(\w+)`, input, "$2 at $1")

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if elapsed := time.Since(start); elapsed > 750*time.Millisecond {
		t.Fatalf("returned %v after the start, want soon after the cancel", elapsed)
	}
}
