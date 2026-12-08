package image

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCompressedMipFiltersStoredAlpha(t *testing.T) {
	block := make([]byte, 16)
	block[0], block[1], block[4] = 0x11, 0x11, 0x11
	texture := Texture{DDS: &DDS{W: 4, H: 4, Format: FormatDXT3, Levels: [][]byte{block}}}
	chain, err := CompleteMipChain(texture)
	if err != nil {
		t.Fatal(err)
	}
	if len(chain.DDS.Levels) != 3 || len(texture.DDS.Levels) != 1 || !bytes.Equal(chain.DDS.Levels[0], block) {
		t.Fatal("mip completion did not preserve the authored level")
	}
	pixel, err := chain.DDS.LevelRGBA(2)
	if err != nil {
		t.Fatal(err)
	}
	if pixel[3] != 17 {
		t.Fatalf("1x1 alpha = %d, want 17 after averaging the stored BC2 level", pixel[3])
	}
}

func TestMipReferenceKeepsAuthoredLevelsAndFallsBackForChangedDDS(t *testing.T) {
	base := make([]byte, 16)
	dds := &DDS{W: 4, H: 4, Format: FormatDXT3, Levels: [][]byte{base}}
	reference := MipReference(t.TempDir())
	name := filepath.Join(string(reference), dds.MipReferenceKey())
	tail := bytes.Repeat([]byte{0x88}, 32)
	if err := os.WriteFile(name, tail, 0600); err != nil {
		t.Fatal(err)
	}
	chain, err := reference.Complete(Texture{DDS: dds})
	if err != nil {
		t.Fatal(err)
	}
	if len(dds.Levels) != 1 || len(chain.DDS.Levels) != 3 || !bytes.Equal(chain.DDS.Levels[0], base) ||
		!bytes.Equal(chain.DDS.Levels[1], tail[:16]) || !bytes.Equal(chain.DDS.Levels[2], tail[16:]) {
		t.Fatal("reference did not preserve the authored level and copy both stored mip levels")
	}
	base[0] = 1
	changed, err := reference.Complete(Texture{DDS: dds})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(changed.DDS.Levels[1], tail[:16]) {
		t.Fatal("changed source reused a reference from different authored bytes")
	}
	base[0] = 0
	if err := os.WriteFile(name, tail[:16], 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := reference.Complete(Texture{DDS: dds}); !errors.Is(err, ErrFormat) {
		t.Fatalf("truncated reference error = %v, want %v", err, ErrFormat)
	}
}

func TestCompleteMipChainCachedRoundTripAndCorruptRecovery(t *testing.T) {
	block := make([]byte, 16)
	block[0], block[1], block[4] = 0x11, 0x11, 0x11
	source := Texture{DDS: &DDS{W: 4, H: 4, Format: FormatDXT3, Levels: [][]byte{block}}}
	want, err := CompleteMipChain(source)
	if err != nil {
		t.Fatal(err)
	}

	cacheDir := t.TempDir()
	first, err := CompleteMipChainCached(source, cacheDir)
	if err != nil {
		t.Fatal(err)
	}
	for i := range want.DDS.Levels {
		if !bytes.Equal(first.DDS.Levels[i], want.DDS.Levels[i]) {
			t.Fatalf("first level %d mismatch", i)
		}
	}

	// Verify cache file was written and matches subsequent cached read.
	cacheFile := filepath.Join(cacheDir, source.DDS.MipReferenceKey())
	if _, err := os.Stat(cacheFile); err != nil {
		t.Fatalf("expected cache file %q: %v", cacheFile, err)
	}
	second, err := CompleteMipChainCached(source, cacheDir)
	if err != nil {
		t.Fatal(err)
	}
	for i := range want.DDS.Levels {
		if !bytes.Equal(second.DDS.Levels[i], want.DDS.Levels[i]) {
			t.Fatalf("cached level %d mismatch", i)
		}
	}

	// Truncate cached file and confirm recovery recomputes exact mip levels.
	if err := os.WriteFile(cacheFile, []byte{1, 2, 3}, 0o600); err != nil {
		t.Fatal(err)
	}
	recovered, err := CompleteMipChainCached(source, cacheDir)
	if err != nil {
		t.Fatal(err)
	}
	for i := range want.DDS.Levels {
		if !bytes.Equal(recovered.DDS.Levels[i], want.DDS.Levels[i]) {
			t.Fatalf("recovered level %d mismatch", i)
		}
	}
}
