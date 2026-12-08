package datapack

import (
	"slices"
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

// Names lists what Build packed, in order.
func TestNames(t *testing.T) {
	b, err := Build(fstest.MapFS{"b/x.bin": {Data: []byte("x")}, "a.bin": {Data: []byte("a")}, "b/y.bin": {}})
	if err != nil {
		t.Fatal(err)
	}
	names, ok := Names(string(b))
	if want := []string{"a.bin", "b/x.bin", "b/y.bin"}; !ok || !slices.Equal(names, want) {
		t.Errorf("Names = %q, %v, want %q", names, ok, want)
	}
	if names, ok := Names(Empty); !ok || len(names) != 0 {
		t.Errorf("Names(Empty) = %q, %v", names, ok)
	}
	if _, ok := Names("IPAK"); ok {
		t.Error("a header cut short is a pack")
	}
}
