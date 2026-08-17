package walreader

import (
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
)

var ErrCRC = errors.New("wal: crc mismatch")

type Frame struct {
	Payload []byte
}

func ReadFrame(r io.Reader) (Frame, error) {
	var hdr [8]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return Frame{}, err
	}
	n := binary.LittleEndian.Uint32(hdr[0:4])
	want := binary.LittleEndian.Uint32(hdr[4:8])
	payload := make([]byte, n)
	if _, err := io.ReadFull(r, payload); err != nil {
		return Frame{}, err
	}
	if crc32.ChecksumIEEE(payload) != want {
		return Frame{}, ErrCRC
	}
	return Frame{Payload: payload}, nil
}

// Replay reads all frames, skipping CRC errors.
func Replay(r io.Reader) ([][]byte, error) {
	var out [][]byte
	for {
		f, err := ReadFrame(r)
		if err == io.EOF {
			break
		}
		if errors.Is(err, ErrCRC) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, f.Payload)
	}
	return out, nil
}
