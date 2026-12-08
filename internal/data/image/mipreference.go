package image

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
)

// MipReference is an optional directory of precomputed compressed mip tails.
// Each file is keyed to the authored DDS levels. A missing entry leaves new
// or modified assets eligible for normal mip generation.
type MipReference string

func (r MipReference) Complete(source Texture) (Texture, error) {
	chain, found, err := r.lookup(source)
	if found || err != nil {
		return chain, err
	}
	return CompleteMipChain(source)
}

func (r MipReference) lookup(source Texture) (Texture, bool, error) {
	d := source.DDS
	if r == "" || d == nil || d.Format == FormatRGBA {
		return Texture{}, false, nil
	}
	sizes := d.MissingCompressedMipSizes()
	if len(sizes) == 0 {
		return Texture{}, false, nil
	}
	name := filepath.Join(string(r), d.MipReferenceKey())
	data, err := os.ReadFile(name)
	if errors.Is(err, os.ErrNotExist) {
		return Texture{}, false, nil
	}
	if err != nil {
		return Texture{}, false, fmt.Errorf("read reference mips: %w", err)
	}
	size := 0
	for _, n := range sizes {
		size += n
	}
	if len(data) != size {
		return Texture{}, false, fmt.Errorf("%w: reference mips %q have %d bytes, want %d", ErrFormat, name, len(data), size)
	}
	chain := *d
	chain.Levels = slices.Clone(d.Levels)
	for _, n := range sizes {
		chain.Levels = append(chain.Levels, data[:n:n])
		data = data[n:]
	}
	return Texture{DDS: &chain}, true, nil
}

// DefaultMipCacheDir returns the per-user directory used to cache generated
// compressed mip tails across launches.
func DefaultMipCacheDir() string {
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		return ""
	}
	return filepath.Join(base, "Shaiya-GX", "mips")
}

// CompleteMipChainCached loads pre-generated compressed mip tails from cacheDir
// or generates them with CompleteMipChain and stores the tail atomically.
func CompleteMipChainCached(source Texture, cacheDir string) (Texture, error) {
	d := source.DDS
	if cacheDir == "" || d == nil || d.Format == FormatRGBA || len(d.MissingCompressedMipSizes()) == 0 {
		return CompleteMipChain(source)
	}
	if chain, found, err := MipReference(cacheDir).lookup(source); found && err == nil {
		return chain, nil
	}
	out, err := CompleteMipChain(source)
	if err != nil {
		return Texture{}, err
	}
	if out.DDS != nil && len(out.DDS.Levels) > len(d.Levels) {
		writeCachedMipTail(cacheDir, d.MipReferenceKey(), out.DDS.Levels[len(d.Levels):])
	}
	return out, nil
}

func writeCachedMipTail(cacheDir, key string, tail [][]byte) {
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return
	}
	size := 0
	for _, lvl := range tail {
		size += len(lvl)
	}
	if size == 0 {
		return
	}
	payload := make([]byte, 0, size)
	for _, lvl := range tail {
		payload = append(payload, lvl...)
	}
	tmp, err := os.CreateTemp(cacheDir, ".mips-*")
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
	if _, err := tmp.Write(payload); err != nil {
		_ = tmp.Close()
		return
	}
	if err := tmp.Close(); err != nil {
		return
	}
	target := filepath.Join(cacheDir, key)
	if err := os.Rename(tmpName, target); err != nil {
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

func (d *DDS) MissingCompressedMipSizes() []int {
	if d.Format < FormatDXT1 || d.Format > FormatDXT5 || d.W < 1 || d.H < 1 || len(d.Levels) == 0 {
		return nil
	}
	count := bits.Len(uint(max(d.W, d.H)))
	var sizes []int
	for level := len(d.Levels); level < count; level++ {
		w, h := max(1, d.W>>level), max(1, d.H>>level)
		sizes = append(sizes, ((w+3)/4)*((h+3)/4)*blockBytes(d.Format))
	}
	return sizes
}

func (d *DDS) MipReferenceKey() string {
	h := sha256.New()
	fmt.Fprintf(h, "gx-mips-v1:%d:%d:%d:%d:", d.W, d.H, d.Format, len(d.Levels))
	for _, level := range d.Levels {
		h.Write(level)
	}
	return hex.EncodeToString(h.Sum(nil))
}
