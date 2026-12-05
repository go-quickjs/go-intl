package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"testing"
)

func TestGzipBytesDeterministic(t *testing.T) {
	input := bytes.Repeat([]byte("go-intl data pack reproducibility check\n"), 64)
	a, err := gzipBytes(input)
	if err != nil {
		t.Fatal(err)
	}
	b, err := gzipBytes(input)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("gzipBytes is not deterministic across calls")
	}
	r, err := gzip.NewReader(bytes.NewReader(a))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if !r.Header.ModTime.IsZero() {
		t.Errorf("ModTime = %v, want zero", r.Header.ModTime)
	}
	if r.Header.OS != 255 {
		t.Errorf("OS = %d, want 255", r.Header.OS)
	}
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, input) {
		t.Fatal("decompressed bytes do not match input")
	}
}
