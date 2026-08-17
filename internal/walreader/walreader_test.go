package walreader_test

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"testing"

	"github.com/LYH2263/go-wal-ledger/internal/walreader"
)

func frame(payload []byte, badCRC bool) []byte {
	crc := crc32.ChecksumIEEE(payload)
	if badCRC {
		crc++
	}
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, uint32(len(payload)))
	binary.Write(&b, binary.LittleEndian, crc)
	b.Write(payload)
	return b.Bytes()
}

func TestReplaySkipsBadKeepsGood(t *testing.T) {
	data := append(frame([]byte("bad"), true), frame([]byte("ok"), false)...)
	got, err := walreader.Replay(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || string(got[0]) != "ok" {
		t.Fatalf("got=%v want [[ok]]", got)
	}
}
