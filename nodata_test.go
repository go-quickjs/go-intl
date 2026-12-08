//go:build gointl_nodata

package intl

import (
	"errors"
	"os"
	"testing"
)

// With -tags gointl_nodata, Embedded has no data, and a service built over
// it says so; given the data directory instead, it answers as the default
// build does.
func TestNoEmbeddedData(t *testing.T) {
	if _, err := Embedded.Open(MarkerNumbers, DataLocale{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Embedded.Open: %v, want ErrNotFound", err)
	}
	de, err := ParseLocale("de")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewNumberFormat(de, NumberFormatOptions{}); err == nil {
		t.Error("NewNumberFormat over no data built a formatter")
	}
	f, err := NewNumberFormatFrom(NewFS(os.DirFS("data")), de, NumberFormatOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.Format(1234567.891); got != "1.234.567,891" {
		t.Errorf("over the data directory: %q", got)
	}
}
