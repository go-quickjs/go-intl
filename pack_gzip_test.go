//go:build gointl_gzip && !gointl_slim && !gointl_nodata

package intl

import (
	"os"
	"testing"

	"github.com/go-quickjs/go-intl/internal/datapack"
)

// TestEmbeddedPackIsCurrent holds the decompressed data.pack.gz embedded under
// -tags gointl_gzip to the data directory.
func TestEmbeddedPackIsCurrent(t *testing.T) {
	want, err := datapack.Build(os.DirFS("data"))
	if err != nil {
		t.Fatal(err)
	}
	if string(want) != embeddedData() {
		t.Fatal("data.pack.gz does not match data/: run go run ./internal/packgen")
	}
}
