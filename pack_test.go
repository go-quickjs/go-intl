//go:build !gointl_nodata && !gointl_zstd_slim

package intl

import (
	"os"
	"testing"

	"github.com/go-quickjs/go-intl/internal/datapack"
)

// TestEmbeddedPackIsCurrent holds the pack the package embeds, data.pack
// or with -tags gointl_zstd data.pack.zst decompressed, to the data
// directory the generators write. Run go run ./internal/packgen after any
// generator.
func TestEmbeddedPackIsCurrent(t *testing.T) {
	want, err := datapack.Build(os.DirFS("data"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := embedded()
	if err != nil {
		t.Fatal(err)
	}
	if string(want) != got {
		t.Fatal("the embedded pack does not match data/: run go run ./internal/packgen")
	}
}
