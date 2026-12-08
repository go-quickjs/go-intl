package datapack

import (
	"testing"
	"testing/fstest"
)

// Empty is what Build makes of no files.
func TestEmpty(t *testing.T) {
	b, err := Build(fstest.MapFS{})
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != Empty || !Valid(Empty) {
		t.Fatalf("Build of nothing is %q, Empty %q", b, Empty)
	}
}
