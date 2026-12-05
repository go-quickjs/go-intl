package date

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	intl "github.com/go-quickjs/go-intl"
)

type emptySource struct{}

func (emptySource) Open(m intl.Marker, d intl.DataLocale) ([]byte, error) {
	return nil, fmt.Errorf("%w: %s for %s", intl.ErrNotFound, m, d)
}

type omitZoneNamesSource struct{ base intl.Source }

func (s omitZoneNamesSource) Open(m intl.Marker, d intl.DataLocale) ([]byte, error) {
	if m == intl.MarkerZoneNamesShared || m == intl.MarkerZoneNames {
		return nil, fmt.Errorf("%w: %s for %s", intl.ErrNotFound, m, d)
	}
	return s.base.Open(m, d)
}

func TestNewWithoutZoneNamesData(t *testing.T) {
	en, err := intl.ParseLocale("en-US")
	if err != nil {
		t.Fatal(err)
	}
	fixedNow := func() time.Time { return time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC) }
	ms := float64(fixedNow().UnixMilli())

	// 1. Source with IANA tz/ data but no zonenamesshared/zonenames.
	noNames := omitZoneNamesSource{base: intl.NewFS(os.DirFS("../data"))}
	shanghai, err := intl.LoadTimeZone(noNames, "Asia/Shanghai")
	if err != nil {
		t.Fatalf("LoadTimeZone(Asia/Shanghai): %v", err)
	}
	env, err := New(Options{
		Source:   noNames,
		Locale:   &en,
		TimeZone: shanghai,
		Now:      fixedNow,
	})
	if err != nil {
		t.Fatalf("date.New without zone names: %v", err)
	}
	if got, want := env.String(ms), "Mon Jan 15 2024 20:00:00 GMT+0800 (GMT+08:00)"; got != want {
		t.Fatalf("env.String = %q, want %q", got, want)
	}
	if got, ok := ISOString(ms); !ok || got != "2024-01-15T12:00:00.000Z" {
		t.Fatalf("ISOString = (%q, %v), want (%q, true)", got, ok, "2024-01-15T12:00:00.000Z")
	}

	// 2. Completely empty Source (as under -tags gointl_nodata) with host time zone.
	emptyEnv, err := New(Options{
		Source: emptySource{},
		Locale: &en,
		Now:    fixedNow,
	})
	if err != nil {
		t.Fatalf("date.New with empty Source: %v", err)
	}
	if s := emptyEnv.String(ms); !strings.Contains(s, "GMT") {
		t.Fatalf("emptyEnv.String = %q, expected GMT offset string", s)
	}
}
