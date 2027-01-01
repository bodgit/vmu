package vmu

import (
	"encoding/binary"
	"fmt"
)

// Files are exchanged using the Nexus (.dci) format. This is the directory
// entry followed by each block, with the order of every four bytes reversed.

// swap returns a copy of b with the order of every four bytes reversed. The
// length must be a multiple of four.
func swap(b []byte) []byte {
	s := make([]byte, len(b))

	for i := 0; i < len(b); i += 4 {
		binary.LittleEndian.PutUint32(s[i:], binary.BigEndian.Uint32(b[i:]))
	}

	return s
}

func (mc *memoryCard) marshalDCI(e entry) ([]byte, error) {
	blocks, err := mc.chain(e.FirstBlock, e.Blocks)
	if err != nil {
		return nil, err
	}

	// The location only makes sense on the original memory card
	e.FirstBlock = 0

	b, err := e.MarshalBinary()
	if err != nil {
		return nil, err
	}

	for _, n := range blocks {
		b = append(b, swap(mc.block[n][:])...)
	}

	return b, nil
}

func unmarshalDCI(b []byte) (entry, []byte, error) {
	var e entry

	n, err := binary.Decode(b, binary.LittleEndian, &e)
	if err != nil {
		return e, nil, fmt.Errorf("unable to read header: %w", err)
	}

	if !e.isValid() || e.filename() == "" {
		return e, nil, errInvalidHeader
	}

	if b = b[n:]; len(b) == 0 || len(b) != int(e.Blocks)*blockSize {
		return e, nil, errInvalidLength
	}

	return e, swap(b), nil
}
