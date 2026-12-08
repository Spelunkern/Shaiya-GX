package dx11

import (
	"bytes"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestResolveShadersCacheHitMissAndInvalidation(t *testing.T) {
	cache := &shaderBlobCache{
		dir:    t.TempDir(),
		memory: map[string][]byte{},
	}
	specs := []shaderSpec{
		{sourceName: "test.hlsl", entry: "vs_main", target: "vs_5_0", source: "float4 vs_main() : SV_POSITION { return 0; }", flags: shaderOptLevel3},
		{sourceName: "test.hlsl", entry: "", target: "cs_5_0", source: "ignored", flags: shaderOptLevel3},
		{sourceName: "test.hlsl", entry: "ps_main", target: "ps_5_0", source: "float4 ps_main() : SV_TARGET { return 1; }", flags: shaderOptLevel3},
	}

	var calls atomic.Int32
	compile := func(spec shaderSpec) ([]byte, error) {
		calls.Add(1)
		return []byte("DXBC-" + spec.entry), nil
	}

	first, err := resolveShaders(specs, cache, compile)
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("first compile calls = %d, want 2", calls.Load())
	}
	if first[1] != nil {
		t.Fatalf("disabled shader slot = %v, want nil", first[1])
	}

	// Second call with empty memory cache must load from disk without recompiling.
	diskOnly := &shaderBlobCache{dir: cache.dir, memory: map[string][]byte{}}
	second, err := resolveShaders(specs, diskOnly, compile)
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("disk cache hit triggered recompiles: calls = %d, want 2", calls.Load())
	}
	for i := range first {
		if !bytes.Equal(first[i], second[i]) {
			t.Fatalf("slot %d mismatch: got %q, want %q", i, second[i], first[i])
		}
	}

	// Corrupt one cached file and verify recovery recompiles only that entry.
	corruptKey := shaderCacheKey(specs[0])
	if err := os.WriteFile(filepath.Join(cache.dir, corruptKey+".dxbc"), []byte("corrupt"), 0o644); err != nil {
		t.Fatal(err)
	}
	diskAfterCorrupt := &shaderBlobCache{dir: cache.dir, memory: map[string][]byte{}}
	repaired, err := resolveShaders(specs, diskAfterCorrupt, compile)
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 {
		t.Fatalf("corrupt cache recovery compile calls = %d, want 3", calls.Load())
	}
	if !bytes.Equal(repaired[0], first[0]) {
		t.Fatalf("repaired bytecode = %q, want %q", repaired[0], first[0])
	}

	// Changing shader source must produce a different key and miss the cache.
	modified := append([]shaderSpec(nil), specs...)
	modified[2].source = "float4 ps_main() : SV_TARGET { return 0.5; }"
	if _, err := resolveShaders(modified, diskAfterCorrupt, compile); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 4 {
		t.Fatalf("modified source compile calls = %d, want 4", calls.Load())
	}
}
