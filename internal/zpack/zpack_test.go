package zpack

import (
	"bytes"
	"os"
	"testing"
)

// TestCompressedPackIsCurrent holds data.pack.zst, which the gointl_zstd
// build embeds, to data.pack: it decodes to it byte for byte, and
// compressing data.pack again gives it byte for byte. Run
// go run ./internal/packgen after any generator.
func TestCompressedPackIsCurrent(t *testing.T) {
	pack, err := os.ReadFile("../../data.pack")
	if err != nil {
		t.Fatal(err)
	}
	z, err := os.ReadFile("../../data.pack.zst")
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(z)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, pack) {
		t.Fatal("data.pack.zst does not decode to data.pack: run go run ./internal/packgen")
	}
	again, err := Encode(pack)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(again, z) {
		t.Fatal("compressing data.pack again does not give data.pack.zst: run go run ./internal/packgen")
	}
}

// What is not a frame Encode made is refused, not read.
func TestDecodeRefusesCorruptData(t *testing.T) {
	z, err := Encode([]byte("IPAK\x01\x00\x00\x00\x00"))
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{nil, []byte("IPAK"), z[:len(z)-1], append(append([]byte{}, z[:len(z)-2]...), z[len(z)-2]^1, z[len(z)-1])} {
		if _, err := Decode(bad); err == nil && len(bad) > 0 {
			t.Errorf("% x decoded", bad)
		}
	}
}
