// Package vmu reads and writes Sega Dreamcast Visual Memory Unit (VMU) images.
package vmu

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"time"
)

// Based on http://mc.pp.se/dc/vms/flashmem.html

const (
	blockSize = 512
	numBlocks = 256
	cardSize  = blockSize * numBlocks

	rootBlock      = 255
	fatBlock       = 254
	directoryBlock = 253
	directorySize  = 13
	userBlocks     = 200

	// Blocks between the directory and the user blocks aren't used. These
	// describe them, along with something unknown.
	hiddenBlocks = 31
	unknown      = 128

	entrySize       = 32
	entriesPerBlock = blockSize / entrySize

	blockFree = 0xfffc
	blockLast = 0xfffa

	signatureByte = 0x55
)

var (
	errBadSignature  = errors.New("bad root block signature")
	errBadRoot       = errors.New("bad root block")
	errBadLink       = errors.New("bad link to next block")
	errTrailingBytes = errors.New("trailing bytes")
)

type root struct {
	Signature      [16]byte
	CustomColor    byte
	Color          [4]byte // Blue, green, red and alpha
	_              [27]byte
	Formatted      timestamp
	_              [8]byte
	LastBlock      uint16
	_              [2]byte
	RootBlock      uint16
	FATBlock       uint16
	FATSize        uint16
	DirectoryBlock uint16
	DirectorySize  uint16
	Icon           uint16
	UserBlocks     uint16
	HiddenBlocks   uint16
	_              [2]byte
	Unknown        uint16
	_              [424]byte
}

func (r *root) hasSignature() bool {
	return bytes.Equal(r.Signature[:], bytes.Repeat([]byte{signatureByte}, len(r.Signature)))
}

type memoryCard struct {
	block [numBlocks][blockSize]byte
	root  root
	fat   [numBlocks]uint16
	// Every slot, including those that aren't used
	directory []entry
}

// MarshalBinary returns the complete image.
func (mc *memoryCard) MarshalBinary() ([]byte, error) {
	for _, x := range []struct {
		block uint16
		data  any
	}{
		{rootBlock, &mc.root},
		{mc.root.FATBlock, &mc.fat},
	} {
		if _, err := binary.Encode(mc.block[x.block][:], binary.LittleEndian, x.data); err != nil {
			return nil, fmt.Errorf("unable to marshal memory card: %w", err)
		}
	}

	blocks, err := mc.chain(mc.root.DirectoryBlock, mc.root.DirectorySize)
	if err != nil {
		return nil, err
	}

	for i := range mc.directory {
		b := mc.block[blocks[i/entriesPerBlock]][i%entriesPerBlock*entrySize:]

		if _, err := binary.Encode(b, binary.LittleEndian, &mc.directory[i]); err != nil {
			return nil, fmt.Errorf("unable to marshal directory entry: %w", err)
		}
	}

	return bytes.Join(mc.slices(), nil), nil
}

// chain returns count blocks starting from first.
func (mc *memoryCard) chain(first, count uint16) ([]uint16, error) {
	if count > numBlocks {
		return nil, errBadLink
	}

	blocks := make([]uint16, 0, count)

	for next := first; len(blocks) < int(count); next = mc.fat[next] {
		// This includes the last and any free blocks
		if next >= numBlocks {
			return nil, errBadLink
		}

		blocks = append(blocks, next)
	}

	return blocks, nil
}

func (mc *memoryCard) count() int {
	count := 0

	for i := range mc.directory {
		if !mc.directory[i].isEmpty() {
			count++
		}
	}

	return count
}

func (mc *memoryCard) readDirectory() error {
	blocks, err := mc.chain(mc.root.DirectoryBlock, mc.root.DirectorySize)
	if err != nil {
		return fmt.Errorf("unable to read directory: %w", err)
	}

	mc.directory = make([]entry, len(blocks)*entriesPerBlock)

	for i := range mc.directory {
		b := mc.block[blocks[i/entriesPerBlock]][i%entriesPerBlock*entrySize:]

		if _, err := binary.Decode(b, binary.LittleEndian, &mc.directory[i]); err != nil {
			return fmt.Errorf("unable to read directory entry: %w", err)
		}
	}

	return nil
}

func (mc *memoryCard) unmarshalBinary(r io.Reader) error {
	for i := range mc.block {
		if _, err := io.ReadFull(r, mc.block[i][:]); err != nil {
			return fmt.Errorf("unable to read block: %w", err)
		}
	}

	if n, _ := io.CopyN(io.Discard, r, 1); n > 0 {
		return errTrailingBytes
	}

	if _, err := binary.Decode(mc.block[rootBlock][:], binary.LittleEndian, &mc.root); err != nil {
		return fmt.Errorf("unable to read root block: %w", err)
	}

	if !mc.root.hasSignature() {
		return errBadSignature
	}

	if mc.root.FATBlock >= numBlocks || mc.root.FATSize != 1 {
		return errBadRoot
	}

	if _, err := binary.Decode(mc.block[mc.root.FATBlock][:], binary.LittleEndian, &mc.fat); err != nil {
		return fmt.Errorf("unable to read FAT: %w", err)
	}

	return mc.readDirectory()
}

func (mc *memoryCard) slices() [][]byte {
	s := make([][]byte, numBlocks)
	for i := range s {
		s[i] = mc.block[i][:]
	}

	return s
}

// allocate returns count free blocks. Mini-games run directly from the flash
// so have to be at the start, everything else is allocated from the end.
func (mc *memoryCard) allocate(count int, game bool) ([]uint16, error) {
	blocks := make([]uint16, 0, min(count, userBlocks))

	for i := range mc.root.UserBlocks {
		if len(blocks) == count {
			break
		}

		n := i
		if !game {
			n = mc.root.UserBlocks - 1 - i
		}

		switch {
		case mc.fat[n] == blockFree:
			blocks = append(blocks, n)
		case game:
			return nil, errNoFreeSpace
		}
	}

	if len(blocks) < count {
		return nil, errNoFreeSpace
	}

	return blocks, nil
}

// add writes a file, either completely or not at all.
func (mc *memoryCard) add(e entry, data []byte) error {
	slot := -1

	for i := range mc.directory {
		switch {
		case mc.directory[i].isEmpty():
			if slot < 0 {
				slot = i
			}
		case mc.directory[i].filename() == e.filename():
			return errDuplicateName
		}
	}

	if slot < 0 {
		return errNoFreeSpace
	}

	blocks, err := mc.allocate(int(e.Blocks), e.Type == typeGame)
	if err != nil {
		return err
	}

	for i, n := range blocks {
		copy(mc.block[n][:], data[i*blockSize:])

		mc.fat[n] = blockLast
		if i+1 < len(blocks) {
			mc.fat[n] = blocks[i+1]
		}
	}

	e.FirstBlock = blocks[0]
	mc.directory[slot] = e

	return nil
}

func newMemoryCard(t time.Time) *memoryCard {
	mc := &memoryCard{
		root: root{
			Formatted:      newTimestamp(t),
			LastBlock:      numBlocks - 1,
			RootBlock:      rootBlock,
			FATBlock:       fatBlock,
			FATSize:        1,
			DirectoryBlock: directoryBlock,
			DirectorySize:  directorySize,
			UserBlocks:     userBlocks,
			HiddenBlocks:   hiddenBlocks,
			Unknown:        unknown,
		},
		directory: make([]entry, directorySize*entriesPerBlock),
	}

	for i := range mc.root.Signature {
		mc.root.Signature[i] = signatureByte
	}

	for i := range mc.fat {
		mc.fat[i] = blockFree
	}

	mc.fat[rootBlock], mc.fat[fatBlock] = blockLast, blockLast

	const last = directoryBlock - directorySize + 1

	for i := uint16(directoryBlock); i > last; i-- {
		mc.fat[i] = i - 1
	}

	mc.fat[last] = blockLast

	return mc
}

// DetectMemoryCard works out if the io.ReaderAt r pointing to the data of size
// bytes looks sufficiently like a VMU image.
func DetectMemoryCard(r io.ReaderAt, size int64) (bool, error) {
	if size != cardSize {
		return false, nil
	}

	var rb root

	sr := io.NewSectionReader(r, rootBlock*blockSize, blockSize)

	if err := binary.Read(sr, binary.LittleEndian, &rb); err != nil {
		return false, fmt.Errorf("unable to read root block: %w", err)
	}

	return rb.hasSignature(), nil
}
