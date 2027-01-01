package vmu

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"
)

var (
	errDuplicateName = errors.New("duplicate name")
	errInvalidHeader = errors.New("invalid header")
	errInvalidLength = errors.New("invalid length")
	errNoFreeSpace   = errors.New("no free space")
)

type fileWriter struct {
	buf *bytes.Buffer
	w   *Writer
}

func (w *fileWriter) Write(p []byte) (int, error) {
	if len(p)+w.buf.Len() > w.maxSize() {
		// Would exceed the maximum size
		return 0, errInvalidLength
	}

	return w.buf.Write(p) //nolint:wrapcheck
}

func (w *fileWriter) Close() error {
	w.w.mu.Lock()
	defer w.w.mu.Unlock()

	return w.close()
}

func (w *fileWriter) maxSize() int {
	return entrySize + userBlocks*blockSize
}

// close adds the file to the memory card. The caller must hold the lock.
func (w *fileWriter) close() error {
	delete(w.w.fw, w)

	e, data, err := unmarshalDCI(w.buf.Bytes())
	if err != nil {
		return err
	}

	return w.w.mc.add(e, data)
}

// A Writer is used for creating a new memory card image with files written to
// it.
type Writer struct {
	mu sync.Mutex
	w  io.Writer
	mc *memoryCard
	fw map[*fileWriter]struct{}

	formatTime time.Time
}

// NewWriter returns a Writer that will write a new memory card to w.
func NewWriter(w io.Writer, options ...func(*Writer) error) (*Writer, error) {
	nw := &Writer{
		w:          w,
		fw:         make(map[*fileWriter]struct{}),
		formatTime: time.Now(),
	}

	for _, option := range options {
		if err := option(nw); err != nil {
			return nil, err
		}
	}

	nw.mc = newMemoryCard(nw.formatTime)

	return nw, nil
}

// Create returns an io.WriteCloser for writing a new file on the memory card.
// The file should be in the Nexus (.dci) format, which is also what is returned
// by File.Open.
func (w *Writer) Create() (io.WriteCloser, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	fw := &fileWriter{new(bytes.Buffer), w}
	w.fw[fw] = struct{}{}

	return fw, nil
}

// Close writes out the memory card to the underlying io.Writer. Any in-flight
// open memory card files are closed first.
func (w *Writer) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	for fw := range w.fw {
		if err := fw.close(); err != nil {
			return err
		}

		delete(w.fw, fw)
	}

	b, err := w.mc.MarshalBinary()
	if err != nil {
		return err
	}

	if n, err := w.w.Write(b); err != nil || n != cardSize {
		if err != nil {
			return fmt.Errorf("unable to write memory card: %w", err)
		}

		return errInvalidLength
	}

	return nil
}

// FormatTime overrides the formatting time, which defaults to the current
// time. There is no time zone on the memory card so it is stored as-is.
func FormatTime(formatTime time.Time) func(*Writer) error {
	return func(w *Writer) error {
		w.formatTime = formatTime

		return nil
	}
}
