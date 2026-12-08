package dx11

/*
#include <stdlib.h>
#include <d3dcompiler.h>
#include "device_windows.h"
*/
import "C"

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unsafe"
)

type shaderSpec struct {
	sourceName string
	entry      string
	target     string
	source     string
	flags      uint32
}

const (
	shaderCacheMagic  = "GXDXBC01"
	shaderCacheHeader = len(shaderCacheMagic) + sha256.Size
	shaderOptLevel3   = uint32(C.D3DCOMPILE_OPTIMIZATION_LEVEL3)
)

type shaderBlobCache struct {
	dir    string
	mu     sync.Mutex
	memory map[string][]byte
}

var defaultShaderCache = &shaderBlobCache{
	dir:    defaultShaderCacheDir(),
	memory: map[string][]byte{},
}

func defaultShaderCacheDir() string {
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		return ""
	}
	return filepath.Join(base, "Shaiya-GX", "dx11-shaders")
}

func shaderCacheKey(spec shaderSpec) string {
	h := sha256.New()
	_, _ = h.Write([]byte("gx-dx11-dxbc-v1\x00"))
	_, _ = h.Write([]byte(spec.sourceName))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(spec.entry))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(spec.target))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(strconv.FormatUint(uint64(spec.flags), 16)))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(spec.source))
	return hex.EncodeToString(h.Sum(nil))
}

func encodeCachedDXBC(bytecode []byte) []byte {
	sum := sha256.Sum256(bytecode)
	out := make([]byte, shaderCacheHeader+len(bytecode))
	copy(out[:len(shaderCacheMagic)], shaderCacheMagic)
	copy(out[len(shaderCacheMagic):shaderCacheHeader], sum[:])
	copy(out[shaderCacheHeader:], bytecode)
	return out
}

func decodeCachedDXBC(raw []byte) ([]byte, bool) {
	if len(raw) <= shaderCacheHeader || string(raw[:len(shaderCacheMagic)]) != shaderCacheMagic {
		return nil, false
	}
	payload := raw[shaderCacheHeader:]
	sum := sha256.Sum256(payload)
	if !bytes.Equal(raw[len(shaderCacheMagic):shaderCacheHeader], sum[:]) {
		return nil, false
	}
	return payload, true
}

func (c *shaderBlobCache) get(key string) ([]byte, bool) {
	c.mu.Lock()
	cached := c.memory[key]
	c.mu.Unlock()
	if len(cached) > 0 {
		return cached, true
	}
	if c.dir == "" {
		return nil, false
	}
	raw, err := os.ReadFile(filepath.Join(c.dir, key+".dxbc"))
	if err != nil {
		return nil, false
	}
	payload, ok := decodeCachedDXBC(raw)
	if !ok {
		return nil, false
	}
	c.mu.Lock()
	if len(c.memory[key]) == 0 {
		c.memory[key] = payload
	}
	c.mu.Unlock()
	return payload, true
}

func (c *shaderBlobCache) put(key string, bytecode []byte) {
	if len(bytecode) == 0 {
		return
	}
	stored := append([]byte(nil), bytecode...)
	c.mu.Lock()
	c.memory[key] = stored
	c.mu.Unlock()
	if c.dir == "" {
		return
	}
	if err := os.MkdirAll(c.dir, 0o755); err != nil {
		return
	}
	target := filepath.Join(c.dir, key+".dxbc")
	tmp, err := os.CreateTemp(c.dir, ".dxbc-*")
	if err != nil {
		return
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(encodeCachedDXBC(stored)); err != nil {
		_ = tmp.Close()
		return
	}
	if err := tmp.Close(); err != nil {
		return
	}
	if err := os.Rename(tmpName, target); err != nil {
		// Windows Rename may fail if destination already exists from a racing process.
		if _, statErr := os.Stat(target); statErr == nil {
			return
		}
		_ = os.Remove(target)
		if os.Rename(tmpName, target) != nil {
			return
		}
	}
	cleanup = false
}

func compileShaderSpec(spec shaderSpec) ([]byte, error) {
	cName := C.CString(spec.sourceName)
	cEntry := C.CString(spec.entry)
	cTarget := C.CString(spec.target)
	defer C.free(unsafe.Pointer(cName))
	defer C.free(unsafe.Pointer(cEntry))
	defer C.free(unsafe.Pointer(cTarget))

	var bytecode, diagnostics *C.ID3DBlob
	result := C.gx_dx11_compile_shader(
		(*C.char)(unsafe.Pointer(unsafe.StringData(spec.source))),
		C.size_t(len(spec.source)),
		cName,
		cEntry,
		cTarget,
		C.UINT(spec.flags),
		&bytecode,
		&diagnostics,
	)
	if bytecode != nil {
		defer C.gx_dx11_release_blob(bytecode)
	}
	if err := shaderError("compile "+spec.entry, result, diagnostics); err != nil {
		return nil, err
	}
	if bytecode == nil {
		return nil, fmt.Errorf("compile %s: empty bytecode", spec.entry)
	}
	size := C.gx_dx11_blob_size(bytecode)
	if size == 0 {
		return nil, fmt.Errorf("compile %s: zero-length bytecode", spec.entry)
	}
	return C.GoBytes(C.gx_dx11_blob_bytes(bytecode), C.int(size)), nil
}

// resolveShaders loads cached DXBC blobs and compiles any cache misses in parallel
// using the cache-configured compiler. Entries with empty entry name stay nil.
func resolveShaders(specs []shaderSpec, cache *shaderBlobCache, compile func(shaderSpec) ([]byte, error)) ([][]byte, error) {
	out := make([][]byte, len(specs))
	type pendingJob struct {
		index int
		key   string
		spec  shaderSpec
	}
	var misses []pendingJob
	for i, spec := range specs {
		if spec.entry == "" {
			continue
		}
		key := shaderCacheKey(spec)
		if cached, ok := cache.get(key); ok {
			out[i] = cached
			continue
		}
		misses = append(misses, pendingJob{index: i, key: key, spec: spec})
	}
	if len(misses) == 0 {
		return out, nil
	}
	// Start the slowest vertex/compute shaders first so parallel workers balance cleanly.
	compileWeight := func(spec shaderSpec) int {
		if spec.target == "vs_5_0" {
			if strings.Contains(spec.entry, "skin") || spec.entry == "vertex_main" {
				return 4
			}
			if strings.Contains(spec.entry, "map") || strings.Contains(spec.entry, "crowd") {
				return 3
			}
			return 2
		}
		if spec.target == "cs_5_0" {
			return 1
		}
		return 0
	}
	slices.SortStableFunc(misses, func(a, b pendingJob) int {
		return compileWeight(b.spec) - compileWeight(a.spec)
	})
	workers := min(max(runtime.NumCPU(), 1), 8, len(misses))
	jobs := make(chan pendingJob, len(misses))
	for _, job := range misses {
		jobs <- job
	}
	close(jobs)

	var wg sync.WaitGroup
	var errMu sync.Mutex
	var errs []error
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				errMu.Lock()
				failed := len(errs) > 0
				errMu.Unlock()
				if failed {
					continue
				}
				code, err := compile(job.spec)
				if err != nil {
					errMu.Lock()
					errs = append(errs, err)
					errMu.Unlock()
					continue
				}
				cache.put(job.key, code)
				out[job.index] = code
			}
		}()
	}
	wg.Wait()
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return out, nil
}

// shaderTable packs Go byte slices into a single C-heap allocation so C functions
// receive C pointers only (never Go pointers inside Go slice elements).
func packShaderTable(blobs [][]byte) (slab unsafe.Pointer, ptrs []unsafe.Pointer, sizes []C.size_t) {
	var total C.size_t
	for _, b := range blobs {
		total += C.size_t(len(b))
	}
	if total == 0 {
		total = 1
	}
	slab = C.malloc(total)
	if slab == nil {
		return nil, nil, nil
	}
	ptrs = make([]unsafe.Pointer, len(blobs))
	sizes = make([]C.size_t, len(blobs))
	offset := uintptr(0)
	for i, b := range blobs {
		if len(b) == 0 {
			continue
		}
		dst := unsafe.Add(slab, offset)
		copy(unsafe.Slice((*byte)(dst), len(b)), b)
		ptrs[i] = dst
		sizes[i] = C.size_t(len(b))
		offset += uintptr(len(b))
	}
	return slab, ptrs, sizes
}
