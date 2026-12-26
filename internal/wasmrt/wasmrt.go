// Package wasmrt holds the wazero setup shared by the provider's WebAssembly-backed function families.
package wasmrt

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

// cacheDir is where compiled machine code is kept between provider processes. It is a variable so tests can redirect it.
var cacheDir = func() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "terraform-provider-burnham", "wazero"), nil
}

/*
Compile returns a runtime with WASI instantiated and wasm compiled into it.

Compiled code is cached on disk, because Terraform starts a fresh provider process several times per run and compiling the larger modules takes seconds. The cache is only an optimisation: if it can't be used (no home directory, a read-only or full disk, a damaged entry) the module is compiled in memory instead.
*/
func Compile(ctx context.Context, wasm []byte, cfg wazero.RuntimeConfig) (wazero.Runtime, wazero.CompiledModule, error) {
	if dir, err := cacheDir(); err == nil {
		if cache, err := wazero.NewCompilationCacheWithDir(dir); err == nil {
			rt, compiled, err := compile(ctx, wasm, cfg.WithCompilationCache(cache))
			if err == nil {
				return rt, compiled, nil
			}
			_ = cache.Close(ctx)
		}
	}
	return compile(ctx, wasm, cfg)
}

func compile(ctx context.Context, wasm []byte, cfg wazero.RuntimeConfig) (wazero.Runtime, wazero.CompiledModule, error) {
	rt := wazero.NewRuntimeWithConfig(ctx, cfg)
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, rt); err != nil {
		_ = rt.Close(ctx)
		return nil, nil, fmt.Errorf("instantiate WASI: %w", err)
	}
	compiled, err := rt.CompileModule(ctx, wasm)
	if err != nil {
		_ = rt.Close(ctx)
		return nil, nil, fmt.Errorf("compile wasm module: %w", err)
	}
	return rt, compiled, nil
}

/*
Detached runs work on its own goroutine and returns as soon as either the work finishes or ctx is done.

It exists so a wasm call can be abandoned without wazero's WithCloseOnContextDone, which leaves compiled code to check for cancellation on every loop iteration and makes loop-heavy engines several times slower. work receives a context that is never cancelled, and an abandoned call runs on until it finishes or the process exits. work must therefore own, and release, everything it uses.
*/
func Detached[T any](ctx context.Context, work func(context.Context) (T, error)) (T, error) {
	var zero T
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	type result struct {
		value T
		err   error
	}
	done := make(chan result, 1)
	go func() {
		value, err := work(context.WithoutCancel(ctx))
		done <- result{value, err}
	}()
	select {
	case r := <-done:
		return r.value, r.err
	case <-ctx.Done():
		return zero, ctx.Err()
	}
}
