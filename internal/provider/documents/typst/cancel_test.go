package typst

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRenderReturnsPromptlyWhenCancelled(t *testing.T) {
	if _, err := Render(context.Background(), Request{Op: "pdf", Source: "warm up"}); err != nil {
		t.Fatal(err)
	}
	long := "#set page(width: 200pt)\n#for i in range(4000) [= Heading #i \n #lorem(60) ]"

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	time.AfterFunc(50*time.Millisecond, cancel)
	start := time.Now()
	_, err := Render(ctx, Request{Op: "pdf", Source: long})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if elapsed := time.Since(start); elapsed > 750*time.Millisecond {
		t.Fatalf("returned %v after the start, want soon after the cancel", elapsed)
	}
}
