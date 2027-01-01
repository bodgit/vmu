package vmu_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/bodgit/vmu"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The time that every VMU Pro image says it was formatted.
func formatTime() time.Time {
	return time.Date(2021, time.March, 2, 9, 0, 0, 0, time.UTC)
}

func read(t *testing.T, f *vmu.File) []byte {
	t.Helper()

	fr, err := f.Open()
	require.NoError(t, err)

	defer func() { _ = fr.Close() }()

	b, err := io.ReadAll(fr)
	require.NoError(t, err)

	return b
}

func write(t *testing.T, w *vmu.Writer, b []byte) error {
	t.Helper()

	fw, err := w.Create()
	require.NoError(t, err)

	_, err = fw.Write(b)
	require.NoError(t, err)

	return fw.Close() //nolint:wrapcheck
}

// file returns a file in the Nexus (.dci) format.
func file(name string, kind byte, blocks int) []byte {
	b := make([]byte, 32+blocks*blockSize)
	b[0] = kind
	copy(b[4:16], name)
	binary.LittleEndian.PutUint16(b[24:], uint16(blocks)) //nolint:gosec

	return b
}

// These were written by a Dreamcast to a VMU Pro, one is copy protected.
func TestCopyIdentical(t *testing.T) {
	t.Parallel()

	for name, protected := range map[string]bool{
		"MK51065-1.vmu":  false,
		"T1401D50-1.vmu": true,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			card := readFile(t, name)

			// The VMU Pro sets a custom colour, which isn't supported
			copy(card[rootOffset+0x10:], make([]byte, 5))

			r, err := vmu.NewReader(bytes.NewReader(card))
			require.NoError(t, err)
			require.Len(t, r.File, 1)
			assert.Equal(t, protected, r.File[0].CopyProtected)

			buf := new(bytes.Buffer)

			w, err := vmu.NewWriter(buf, vmu.FormatTime(formatTime()))
			require.NoError(t, err)
			require.NoError(t, write(t, w, read(t, r.File[0])))
			require.NoError(t, w.Close())

			assert.True(t, bytes.Equal(card, buf.Bytes()))
		})
	}
}

func TestCopyAll(t *testing.T) {
	t.Parallel()

	want, err := vmu.NewReader(bytes.NewReader(readFile(t, "MemoryCard1-1.vmu")))
	require.NoError(t, err)

	buf := new(bytes.Buffer)

	w, err := vmu.NewWriter(buf)
	require.NoError(t, err)

	for _, f := range want.File {
		require.NoError(t, write(t, w, read(t, f)))
	}

	require.NoError(t, w.Close())

	got, err := vmu.NewReader(buf)
	require.NoError(t, err)
	require.Len(t, got.File, len(want.File))

	for i, f := range got.File {
		assert.Equal(t, want.File[i].FileHeader, f.FileHeader)
		assert.Equal(t, read(t, want.File[i]), read(t, f))
	}
}

func TestWriterGame(t *testing.T) {
	t.Parallel()

	buf := new(bytes.Buffer)

	w, err := vmu.NewWriter(buf)
	require.NoError(t, err)
	require.NoError(t, write(t, w, file("DATA", 0x33, 72)))
	require.NoError(t, write(t, w, file("GAME", 0xcc, 128)))
	require.Error(t, write(t, w, file("FULL", 0x33, 1)))
	require.NoError(t, w.Close())

	card := bytes.Clone(buf.Bytes())

	r, err := vmu.NewReader(buf)
	require.NoError(t, err)
	require.Len(t, r.File, 2)
	assert.True(t, r.File[1].Game)

	// Has to be contiguous from the start of the flash
	assert.Equal(t, uint16(0), binary.LittleEndian.Uint16(card[directoryOffset+32+2:]))

	for i := range 127 {
		assert.Equal(t, uint16(i+1), binary.LittleEndian.Uint16(card[fatOffset+i*2:]))
	}
}

func TestWriterErrors(t *testing.T) {
	t.Parallel()

	w, err := vmu.NewWriter(io.Discard)
	require.NoError(t, err)
	require.NoError(t, write(t, w, file("A", 0x33, 1)))

	for name, b := range map[string][]byte{
		"nothing":   nil,
		"header":    file("B", 0x33, 1)[:31],
		"type":      file("B", 0x00, 1),
		"name":      file("", 0x33, 1),
		"no blocks": file("B", 0x33, 0),
		"truncated": file("B", 0x33, 2)[:32+blockSize],
		"duplicate": file("A", 0x33, 1),
		"space":     file("B", 0x33, 200),
		"game":      file("B", 0xcc, 200),
	} {
		require.Error(t, write(t, w, b), name)
	}

	fw, err := w.Create()
	require.NoError(t, err)

	_, err = fw.Write(make([]byte, cardSize))
	require.Error(t, err)
	require.Error(t, fw.Close())

	// None of the failures used any space
	require.NoError(t, write(t, w, file("B", 0x33, 199)))
	require.NoError(t, w.Close())
}

func TestWriterCloseOpenFile(t *testing.T) {
	t.Parallel()

	buf := new(bytes.Buffer)

	w, err := vmu.NewWriter(buf)
	require.NoError(t, err)

	fw, err := w.Create()
	require.NoError(t, err)

	_, err = fw.Write(file("OPEN", 0x33, 1))
	require.NoError(t, err)

	// The file is still open
	require.NoError(t, w.Close())

	r, err := vmu.NewReader(buf)
	require.NoError(t, err)
	require.Len(t, r.File, 1)
	assert.Equal(t, "OPEN", r.File[0].Name)
}

func ExampleWriter() {
	buf := new(bytes.Buffer)

	w, err := vmu.NewWriter(buf)
	if err != nil {
		panic(err)
	}

	if err := w.Close(); err != nil {
		panic(err)
	}

	fmt.Println(buf.Len())
	// Output: 131072
}
