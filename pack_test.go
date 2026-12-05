package intl

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"testing"

	"github.com/go-quickjs/go-intl/internal/datapack"
)

// TestPackFilesAreCurrent holds data.pack, data.pack.gz, and data_slim.pack.gz
// to the data directory the generators write. Run go run ./internal/packgen
// after any generator.
func TestPackFilesAreCurrent(t *testing.T) {
	fsys := os.DirFS("data")
	wantFull, err := datapack.Build(fsys)
	if err != nil {
		t.Fatal(err)
	}
	gotFull, err := os.ReadFile("data.pack")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotFull, wantFull) {
		t.Fatal("data.pack does not match data/: run go run ./internal/packgen")
	}

	gotGZ := gunzipFile(t, "data.pack.gz")
	if !bytes.Equal(gotGZ, wantFull) {
		t.Fatal("data.pack.gz does not match data/: run go run ./internal/packgen")
	}

	wantSlim, err := datapack.BuildFiltered(fsys, datapack.SlimKeep)
	if err != nil {
		t.Fatal(err)
	}
	gotSlim := gunzipFile(t, "data_slim.pack.gz")
	if !bytes.Equal(gotSlim, wantSlim) {
		t.Fatal("data_slim.pack.gz does not match data/: run go run ./internal/packgen")
	}
}

func gunzipFile(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	r, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	defer r.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return b
}
