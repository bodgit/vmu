package vmu_test

import (
	"bytes"
	"io"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/bodgit/vmu"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFS(t *testing.T) {
	t.Parallel()

	rc, err := vmu.OpenReader(filepath.Join("testdata", "MemoryCard1-1.vmu"))
	require.NoError(t, err)

	defer func() { _ = rc.Close() }()

	require.NoError(t, fstest.TestFS(rc, "ICONDATA_VMS", "xenocrisis", "GTA2DATA.SVG", "QUAKE3_ARENA"))
}

func TestReader(t *testing.T) {
	t.Parallel()

	r, err := vmu.NewReader(bytes.NewReader(readFile(t, "MemoryCard1-1.vmu")))
	require.NoError(t, err)
	require.Len(t, r.File, 10)

	// The timestamp on this isn't valid
	assert.Equal(t, "xenocrisis", r.File[1].Name)
	assert.True(t, r.File[1].Modified.IsZero())

	f := r.File[9]
	assert.Equal(t, "QUAKE3_ARENA", f.Name)
	assert.Equal(t, time.Date(2025, time.November, 3, 15, 22, 42, 0, time.UTC), f.Modified)
	assert.Equal(t, int64(32+25*blockSize), f.Size)
	assert.False(t, f.Game)
	assert.False(t, f.CopyProtected)

	fr, err := f.Open()
	require.NoError(t, err)

	b, err := io.ReadAll(fr)
	require.NoError(t, err)
	assert.Len(t, b, int(f.Size))

	// The header isn't swapped, the data is
	assert.Equal(t, "QUAKE3_ARENA", string(b[4:16]))
	assert.Equal(t, "kauQII erA I ane", string(b[32:48]))
}

func TestReaderErrors(t *testing.T) {
	t.Parallel()

	card := readFile(t, "MK51065-1.vmu")

	modify := func(offset int, x ...byte) []byte {
		b := bytes.Clone(card)
		copy(b[offset:], x)

		return b
	}

	for name, b := range map[string][]byte{
		"no data":                nil,
		"short":                  card[:cardSize-1],
		"long":                   append(bytes.Clone(card), 0),
		"signature":              modify(rootOffset, 0),
		"FAT location":           modify(rootOffset+0x46, 0, 1),
		"FAT size":               modify(rootOffset+0x48, 2),
		"directory location":     modify(rootOffset+0x4a, 0, 1),
		"directory size":         modify(rootOffset+0x4c, 14),
		"directory size is huge": modify(rootOffset+0x4c, 0xff, 0xff),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := vmu.NewReader(bytes.NewReader(b))
			assert.Error(t, err)
		})
	}

	// These only affect the one file
	for name, b := range map[string][]byte{
		"first block": modify(directoryOffset+2, 0, 1),
		"free block":  modify(directoryOffset+2, 0, 0),
		"too short":   modify(fatOffset+199*2, 0xfa, 0xff),
		"loop":        modify(directoryOffset+0x18, 0xff, 0xff),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			r, err := vmu.NewReader(bytes.NewReader(b))
			require.NoError(t, err)
			require.Len(t, r.File, 1)

			_, err = r.File[0].Open()
			assert.Error(t, err)
		})
	}
}
