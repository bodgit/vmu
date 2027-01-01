package vmu_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/bodgit/vmu"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	blockSize = 512
	cardSize  = 256 * blockSize

	rootOffset      = 255 * blockSize
	fatOffset       = 254 * blockSize
	directoryOffset = 253 * blockSize
)

func readFile(t *testing.T, name string) []byte {
	t.Helper()

	b, err := os.ReadFile(filepath.Join("testdata", name)) //nolint:gosec
	require.NoError(t, err)

	return b
}

func TestDetectMemoryCard(t *testing.T) {
	t.Parallel()

	card := readFile(t, "MemoryCard1-1.vmu")

	tables := map[string]struct {
		b    []byte
		want bool
	}{
		"good":    {card, true},
		"blank":   {make([]byte, cardSize), false},
		"short":   {card[blockSize:], false},
		"no data": {nil, false},
	}

	for name, table := range tables {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := vmu.DetectMemoryCard(bytes.NewReader(table.b), int64(len(table.b)))
			require.NoError(t, err)
			assert.Equal(t, table.want, got)
		})
	}
}
