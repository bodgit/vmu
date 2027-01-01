package vmu

import (
	"bytes"
	"encoding/binary"
	"time"
)

const (
	typeNone byte = 0x00
	typeData byte = 0x33
	typeGame byte = 0xcc

	copyProtected byte = 0xff
)

// timestamp is the century, year, month, day, hour, minute, second and day of
// the week, which starts on Monday. Each byte is binary coded decimal.
type timestamp [8]byte

func toBCD(i int) byte {
	return byte(i/10<<4 | i%10) //nolint:gosec
}

func newTimestamp(t time.Time) timestamp {
	return timestamp{
		toBCD(t.Year() / 100), toBCD(t.Year() % 100), toBCD(int(t.Month())), toBCD(t.Day()),
		toBCD(t.Hour()), toBCD(t.Minute()), toBCD(t.Second()), toBCD((int(t.Weekday()) + 6) % 7),
	}
}

// time returns the zero time if the timestamp isn't valid, which is the case
// with some homebrew. There is no time zone so UTC is assumed.
func (ts timestamp) time() time.Time {
	var v [7]int

	for i := range v {
		hi, lo := int(ts[i]>>4), int(ts[i]&0x0f)
		if hi > 9 || lo > 9 {
			return time.Time{}
		}

		v[i] = hi*10 + lo
	}

	t := time.Date(v[0]*100+v[1], time.Month(v[2]), v[3], v[4], v[5], v[6], 0, time.UTC)

	// Anything out of range, such as the 31st of February, is normalised
	if want := newTimestamp(t); !bytes.Equal(want[:7], ts[:7]) {
		return time.Time{}
	}

	return t
}

type entry struct {
	Type         byte
	Protect      byte
	FirstBlock   uint16
	Name         [12]byte
	Created      timestamp
	Blocks       uint16
	HeaderOffset uint16
	_            [4]byte
}

func (e *entry) MarshalBinary() ([]byte, error) {
	return binary.Append(nil, binary.LittleEndian, e) //nolint:wrapcheck
}

func (e *entry) isEmpty() bool {
	return e.Type == typeNone
}

func (e *entry) isValid() bool {
	return e.Type == typeData || e.Type == typeGame
}

func (e *entry) filename() string {
	name, _, _ := bytes.Cut(e.Name[:], []byte{0x00})

	return string(bytes.TrimRight(name, " "))
}
