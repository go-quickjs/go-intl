//go:build gointl_slim && !gointl_nodata

package intl

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/go-quickjs/go-intl/internal/datapack"
)

// TestEmbeddedPackIsCurrent holds the decompressed data_slim.pack.gz embedded
// under -tags gointl_slim to datapack.BuildFiltered(data, datapack.SlimKeep).
func TestEmbeddedPackIsCurrent(t *testing.T) {
	want, err := datapack.BuildFiltered(os.DirFS("data"), datapack.SlimKeep)
	if err != nil {
		t.Fatal(err)
	}
	if string(want) != embeddedData() {
		t.Fatal("data_slim.pack.gz does not match data/: run go run ./internal/packgen")
	}
}

func TestSlimEmbeddedServices(t *testing.T) {
	en := mustParse(t, "en-US")
	de := mustParse(t, "de-DE")
	zh := mustParse(t, "zh-CN")
	ja := mustParse(t, "ja-JP")

	// NumberFormat across locales and styles (currency, unit, compact).
	nf, err := NewNumberFormat(de, NumberFormatOptions{Style: StyleCurrency, Currency: "EUR"})
	if err != nil {
		t.Fatalf("NewNumberFormat(de-DE): %v", err)
	}
	if got := nf.Format(1234.5); got != "1.234,50\u00a0€" {
		t.Fatalf("de-DE EUR = %q, want %q", got, "1.234,50\u00a0€")
	}
	zhNF, err := NewNumberFormat(zh, NumberFormatOptions{Style: StyleUnit, Unit: "kilometer-per-hour"})
	if err != nil {
		t.Fatalf("NewNumberFormat(zh-CN, unit): %v", err)
	}
	if got := zhNF.Format(80); !strings.Contains(got, "80") {
		t.Fatalf("zh-CN unit = %q, expected formatted value containing 80", got)
	}

	// DateTimeFormat with IANA zone and graceful GMT offset degradation for timeZoneName.
	when := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	df, err := NewDateTimeFormat(en, DateTimeFormatOptions{
		TimeZone:     "Asia/Shanghai",
		Year:         WidthNumeric,
		Month:        Width2Digit,
		Day:          Width2Digit,
		TimeZoneName: ZoneShort,
	})
	if err != nil {
		t.Fatalf("NewDateTimeFormat(en-US, ZoneShort): %v", err)
	}
	if got := df.Format(when); got != "01/15/2024, GMT+8" {
		t.Fatalf("DateTimeFormat(ZoneShort) = %q, want %q", got, "01/15/2024, GMT+8")
	}
	jaDF, err := NewDateTimeFormat(ja, DateTimeFormatOptions{
		TimeZone:  "Asia/Tokyo",
		DateStyle: LengthLong,
	})
	if err != nil {
		t.Fatalf("NewDateTimeFormat(ja-JP): %v", err)
	}
	if got := jaDF.Format(when); got != "2024年1月15日" {
		t.Fatalf("ja-JP DateStyle=long = %q, want %q", got, "2024年1月15日")
	}

	// PluralRules, ListFormat, RelativeTimeFormat, DurationFormat, Normalizer.
	pr, err := NewPluralRules(en, PluralRulesOptions{})
	if err != nil {
		t.Fatalf("NewPluralRules: %v", err)
	}
	if got := pr.Select(1); got != PluralOne {
		t.Fatalf("PluralRules(1) = %v, want PluralOne", got)
	}

	lf, err := NewListFormat(en, ListFormatOptions{})
	if err != nil {
		t.Fatalf("NewListFormat: %v", err)
	}
	if got := lf.Format([]string{"a", "b", "c"}); got != "a, b, and c" {
		t.Fatalf("ListFormat = %q, want %q", got, "a, b, and c")
	}

	rtf, err := NewRelativeTimeFormat(en, RelativeTimeFormatOptions{Numeric: RelativeAuto})
	if err != nil {
		t.Fatalf("NewRelativeTimeFormat: %v", err)
	}
	if got := rtf.Format(1, RelativeDay); got != "tomorrow" {
		t.Fatalf("RelativeTimeFormat(+1 day) = %q, want %q", got, "tomorrow")
	}

	durf, err := NewDurationFormat(en, DurationFormatOptions{})
	if err != nil {
		t.Fatalf("NewDurationFormat: %v", err)
	}
	var dur Duration
	dur[DurationHours] = 1
	dur[DurationMinutes] = 30
	if got, err := durf.Format(dur); err != nil || got != "1 hr, 30 min" {
		t.Fatalf("DurationFormat = (%q, %v), want (%q, nil)", got, err, "1 hr, 30 min")
	}

	norm, err := NewNormalizer()
	if err != nil {
		t.Fatalf("NewNormalizer: %v", err)
	}
	if got := norm.Normalize("e\u0301", NFC); got != "\u00e9" {
		t.Fatalf("NFC = %q, want %q", got, "\u00e9")
	}

	// Collator falls back cleanly to root UCA for every locale.
	for _, loc := range []Locale{en, de, zh} {
		col, err := NewCollator(loc, CollatorOptions{})
		if err != nil {
			t.Fatalf("NewCollator(%s): %v", loc, err)
		}
		if col.Compare("apple", "banana") >= 0 {
			t.Fatalf("Collator(%s).Compare(apple, banana) >= 0", loc)
		}
	}

	// Segmenter keeps grapheme, sentence, and rule-based word segmentation without dicts.
	seg, err := NewSegmenter(en, SegmenterOptions{Granularity: GranularityWord})
	if err != nil {
		t.Fatalf("NewSegmenter(word): %v", err)
	}
	u16 := utf16.Encode([]rune("Hello, world!"))
	var words []string
	for _, s := range seg.Segment(u16).All() {
		if s.IsWordLike {
			words = append(words, string(utf16.Decode(u16[s.Index:s.End])))
		}
	}
	if got := strings.Join(words, "|"); got != "Hello|world" {
		t.Fatalf("Segmenter(en, word) = %q, want %q", got, "Hello|world")
	}

	// DisplayNames data is intentionally omitted in the slim pack.
	if _, err := NewDisplayNames(en, DisplayNamesOptions{Kind: DisplayRegion}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("NewDisplayNames error = %v, want ErrNotFound", err)
	}
}
