package bsp

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"

	"github.com/ampersoftware/bsplayout/internal/bsptest"
)

func TestLZMADecoder_ConvertHeaderRewritesValvesHeader(t *testing.T) {
	valve := []byte{
		'L', 'Z', 'M', 'A',
		0x00, 0x00, 0x02, 0x00, // actualSize 131072
		0x03, 0x00, 0x00, 0x00, // lzmaSize 3
		0x5d, 0x00, 0x00, 0x01, 0x00, // properties, dictionary 65536
		0xaa, 0xbb, 0xcc, 0xdd, // payload and a byte that follows it
	}
	header, payload, size, err := newLZMADecoder(0).convertHeader(valve)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{0x5d, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x02, 0x00, 0x00, 0x00, 0x00, 0x00}
	if !bytes.Equal(header, want) || !bytes.Equal(payload, []byte{0xaa, 0xbb, 0xcc}) || size != 131072 {
		t.Errorf("convertHeader() = % x, % x, %d", header, payload, size)
	}
}

func TestLZMADecoder_ConvertHeaderClampsTheDictionary(t *testing.T) {
	for _, tc := range []struct{ size, dict, want uint32 }{
		{1 << 20, 0xffffffff, 1 << 20},
		{10, 0xffffffff, minDictSize},
		{1 << 20, 1 << 16, 1 << 16},
	} {
		data := append([]byte("LZMA"), make([]byte, 13)...)
		binary.LittleEndian.PutUint32(data[4:], tc.size)
		binary.LittleEndian.PutUint32(data[13:], tc.dict)
		header, _, _, err := newLZMADecoder(0).convertHeader(data)
		if err != nil {
			t.Fatal(err)
		}
		if got := binary.LittleEndian.Uint32(header[1:]); got != tc.want {
			t.Errorf("size %d, dictionary %d: got %d, want %d", tc.size, tc.dict, got, tc.want)
		}
	}
}

func TestLZMADecoder_ConvertHeaderRejectsAPayloadLongerThanTheData(t *testing.T) {
	data := append([]byte("LZMA"), make([]byte, 13)...)
	binary.LittleEndian.PutUint32(data[8:], 1)
	if _, _, _, err := newLZMADecoder(0).convertHeader(data); err == nil {
		t.Error("convertHeader() accepted a payload past the end")
	}
}

func TestLZMADecoder_IsValveLooksForTheSignature(t *testing.T) {
	d := newLZMADecoder(0)
	if !d.isValve(append([]byte("LZMA"), make([]byte, 13)...)) || d.isValve([]byte("LZMA")) || d.isValve(make([]byte, 20)) {
		t.Error("isValve() is wrong")
	}
}

func TestLZMADecoder_DecompressRoundTripsAndChecksSizes(t *testing.T) {
	want := []byte(strings.Repeat("the cart has reached the checkpoint ", 500))
	packed := bsptest.Compress(want)

	got, err := newLZMADecoder(int64(len(want))).decompress(append(bytes.Clone(packed), "trailing"...))
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("decompress() = %d bytes, %v", len(got), err)
	}
	if _, err = newLZMADecoder(int64(len(want) - 1)).decompress(packed); err == nil {
		t.Error("the size limit was ignored")
	}

	lying := bytes.Clone(packed)
	binary.LittleEndian.PutUint32(lying[4:], uint32(len(want)+1))
	if _, err = newLZMADecoder(1 << 20).decompress(lying); err == nil {
		t.Error("a wrong uncompressed size was accepted")
	}
	for _, n := range []int{0, 4, 16, 17, 20, len(packed) - 1} {
		if _, err = newLZMADecoder(1 << 20).decompress(packed[:n]); err == nil {
			t.Errorf("input cut to %d bytes was accepted", n)
		}
	}
}

func FuzzLZMADecoder(f *testing.F) {
	f.Add(bsptest.Compress([]byte("hello hello hello")))
	f.Fuzz(func(t *testing.T, data []byte) {
		if out, err := newLZMADecoder(1 << 20).decompress(data); err == nil && len(out) > 1<<20 {
			t.Errorf("%d bytes", len(out))
		}
	})
}
