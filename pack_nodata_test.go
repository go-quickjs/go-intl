//go:build gointl_nodata

package intl

import (
	"errors"
	"os"
	"testing"

	"github.com/go-quickjs/go-intl/internal/datapack"
)

// TestEmbeddedPackIsCurrent verifies that -tags gointl_nodata embeds an empty
// valid pack and returns ErrNotFound for Embedded lookups.
func TestEmbeddedPackIsCurrent(t *testing.T) {
	if !datapack.Valid(embeddedData()) {
		t.Fatal("empty embedded pack is not valid")
	}
	if _, err := Embedded.Open(MarkerAvailable, DataLocale{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Embedded.Open(available) = %v, want ErrNotFound", err)
	}
}

func TestNoDataExternalSource(t *testing.T) {
	loc := mustParse(t, "de-DE")
	if _, err := NewNumberFormat(loc, NumberFormatOptions{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("NewNumberFormat(Embedded) = %v, want ErrNotFound", err)
	}
	src := NewFS(os.DirFS("data"))
	nf, err := NewNumberFormatFrom(src, loc, NumberFormatOptions{Style: StyleCurrency, Currency: "EUR"})
	if err != nil {
		t.Fatalf("NewNumberFormatFrom(data/): %v", err)
	}
	if got := nf.Format(1234.5); got != "1.234,50\u00a0€" {
		t.Fatalf("de-DE EUR from data/ = %q, want %q", got, "1.234,50\u00a0€")
	}
}
