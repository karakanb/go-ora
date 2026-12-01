package network

import (
	"bytes"
	"testing"
)

func TestAppendInBufferKeepsEarlierSlicesAndIndexes(t *testing.T) {
	s := &Session{}
	s.appendInBuffer([]byte("abcdef"))
	first, err := s.read(4)
	if err != nil || string(first) != "abcd" {
		t.Fatalf("read = %q, %v", first, err)
	}
	s.breakIndex = 5
	s.appendInBuffer([]byte("ghij"))
	if string(first) != "abcd" {
		t.Fatalf("earlier slice changed to %q", first)
	}
	if s.index != 0 || s.breakIndex != 1 || s.shifted != 4 {
		t.Fatalf("index=%d breakIndex=%d shifted=%d", s.index, s.breakIndex, s.shifted)
	}
	rest, err := s.read(6)
	if err != nil || string(rest) != "efghij" {
		t.Fatalf("read = %q, %v", rest, err)
	}
	if cap(rest) != len(rest) {
		t.Fatalf("returned slice must be capped, cap=%d", cap(rest))
	}
	_ = append(rest, 'x')
	if !bytes.Equal(s.inBuffer, []byte("efghij")) {
		t.Fatalf("buffer modified through returned slice: %q", s.inBuffer)
	}
}
