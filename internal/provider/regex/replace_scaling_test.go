package regex

import (
	"strings"
	"testing"
	"time"
)

// A replacement that references capture groups used to rescan the whole output after every match, so 4x the input took about 14x as long.
func TestReplaceWithGroupReferencesScalesLinearly(t *testing.T) {
	const line = "user=alice@example.com id=12345 role=admin; "
	elapsed := func(lines int) time.Duration {
		input := strings.Repeat(line, lines)
		best := time.Duration(1<<63 - 1)
		for range 3 {
			start := time.Now()
			out := decodeString(t, run(t, opReplace, `(\w+)@(\w+)`, input, "$2 at ${1}$$"))
			best = min(best, time.Since(start))
			if want := strings.Repeat("user=example at alice$.com id=12345 role=admin; ", lines); out != want {
				t.Fatalf("wrong replacement output for %d lines", lines)
			}
		}
		return best
	}
	small, large := elapsed(8_000), elapsed(32_000)
	if large > 8*small {
		t.Fatalf("4x the input took %.1fx as long (%v then %v), want about 4x", float64(large)/float64(small), small, large)
	}
}
