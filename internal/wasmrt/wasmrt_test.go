package wasmrt

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/tetratelabs/wazero"
)

// tinyModule is the smallest wasm module with a function body, so compiling it produces a cache entry.
var tinyModule = []byte{
	0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00,
	0x01, 0x04, 0x01, 0x60, 0x00, 0x00,
	0x03, 0x02, 0x01, 0x00,
	0x0a, 0x04, 0x01, 0x02, 0x00, 0x0b,
}

func useCacheDir(t *testing.T, dir string) {
	t.Helper()
	old := cacheDir
	cacheDir = func() (string, error) { return dir, nil }
	t.Cleanup(func() { cacheDir = old })
}

func compileTiny(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	rt, compiled, err := Compile(ctx, tinyModule, wazero.NewRuntimeConfig())
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	defer rt.Close(ctx)
	if compiled == nil {
		t.Fatal("Compile returned a nil module")
	}
}

func files(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			out = append(out, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestCompilePersistsToCacheDir(t *testing.T) {
	dir := t.TempDir()
	useCacheDir(t, dir)
	compileTiny(t)
	if len(files(t, dir)) == 0 {
		t.Fatal("no compiled code was written to the cache directory")
	}
}

func TestCompileWithoutUsableCacheDir(t *testing.T) {
	notADir := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(notADir, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	useCacheDir(t, notADir)
	compileTiny(t)
}

func TestCompileWithCorruptCacheEntry(t *testing.T) {
	dir := t.TempDir()
	useCacheDir(t, dir)
	compileTiny(t)
	for _, f := range files(t, dir) {
		if err := os.WriteFile(f, []byte("garbage"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	compileTiny(t)
}

func TestDetachedReturnsResult(t *testing.T) {
	got, err := Detached(context.Background(), func(context.Context) (int, error) { return 7, nil })
	if err != nil || got != 7 {
		t.Fatalf("got (%d, %v), want (7, nil)", got, err)
	}
}

func TestDetachedReturnsOnCancelWithoutStoppingTheWork(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	release := make(chan struct{})
	workErr := make(chan error, 1)
	time.AfterFunc(10*time.Millisecond, cancel)
	_, err := Detached(ctx, func(inner context.Context) (int, error) {
		<-release
		workErr <- inner.Err()
		return 0, nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	close(release)
	if err := <-workErr; err != nil {
		t.Fatalf("the work's context was cancelled: %v", err)
	}
}

func TestDetachedDoesNotStartWhenAlreadyCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ran := make(chan struct{}, 1)
	_, err := Detached(ctx, func(context.Context) (int, error) {
		ran <- struct{}{}
		return 0, nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	select {
	case <-ran:
		t.Fatal("work ran despite a cancelled context")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestCompileWithReadOnlyCacheDir(t *testing.T) {
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("directory permissions are not enforced here")
	}
	dir := t.TempDir()
	useCacheDir(t, dir)
	compileTiny(t)
	var dirs []string
	for _, f := range files(t, dir) {
		dirs = append(dirs, filepath.Dir(f))
		if err := os.Remove(f); err != nil {
			t.Fatal(err)
		}
	}
	for _, d := range dirs {
		if err := os.Chmod(d, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(d, 0o700) })
	}
	compileTiny(t)
}
