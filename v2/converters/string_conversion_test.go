package converters

import (
	"bytes"
	"testing"
)

func TestStringConverterEncodeUTF8(t *testing.T) {
	input := "héllo wörld 𝄞"
	for _, langID := range []int{870, 871, 872, 873} {
		conv := &StringConverter{LangID: langID}
		if got := conv.Encode(input); !bytes.Equal(got, []byte(input)) {
			t.Fatalf("LangID %d: Encode = %x, want %x", langID, got, []byte(input))
		}
		if got := conv.Decode(conv.Encode(input)); got != input {
			t.Fatalf("LangID %d: round trip = %q, want %q", langID, got, input)
		}
		allocs := testing.AllocsPerRun(100, func() { _ = conv.Encode(input) })
		if allocs > 1 {
			t.Fatalf("LangID %d: Encode allocated %.0f times, want at most 1", langID, allocs)
		}
	}
}

func TestStringConverterEncodeUTF16(t *testing.T) {
	input := "aé𝄞"
	tests := []struct {
		langID int
		want   []byte
	}{
		{2000, []byte{0x00, 0x61, 0x00, 0xE9, 0xD8, 0x34, 0xDD, 0x1E}},
		{2002, []byte{0x61, 0x00, 0xE9, 0x00, 0x34, 0xD8, 0x1E, 0xDD}},
	}
	for _, tt := range tests {
		conv := &StringConverter{LangID: tt.langID}
		if got := conv.Encode(input); !bytes.Equal(got, tt.want) {
			t.Fatalf("LangID %d: Encode = %x, want %x", tt.langID, got, tt.want)
		}
		if got := conv.Decode(tt.want); got != input {
			t.Fatalf("LangID %d: Decode = %q, want %q", tt.langID, got, input)
		}
	}
}

func TestStringConverterEncodeSingleByte(t *testing.T) {
	conv := &StringConverter{LangID: 1, eReplace: '?', eBuffer: map[int]int{'a': 0x61, 0xE9: 0xE9}}
	if got, want := conv.Encode("aéz"), []byte{0x61, 0xE9, '?'}; !bytes.Equal(got, want) {
		t.Fatalf("Encode = %x, want %x", got, want)
	}
	if got := (&StringConverter{LangID: 1}).Encode("abc"); !bytes.Equal(got, []byte("abc")) {
		t.Fatalf("Encode without table = %q, want %q", got, "abc")
	}
}
