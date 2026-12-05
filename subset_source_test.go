package intl

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

type omitSource struct {
	base Source
	omit func(m Marker) bool
}

func (s omitSource) Open(m Marker, d DataLocale) ([]byte, error) {
	if s.omit(m) {
		return nil, fmt.Errorf("%w: %s for %s", ErrNotFound, m, d)
	}
	return s.base.Open(m, d)
}

func TestMissingZoneNamesDegradesToOffset(t *testing.T) {
	full := NewFS(os.DirFS("data"))
	src := omitSource{
		base: full,
		omit: func(m Marker) bool {
			return m == MarkerZoneNamesShared || m == MarkerZoneNames
		},
	}

	loc := mustParse(t, "en-US")
	shanghai, err := LoadTimeZone(src, "Asia/Shanghai")
	if err != nil {
		t.Fatalf("LoadTimeZone: %v", err)
	}
	now := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)

	got, err := TimeZoneDisplayName(src, loc, shanghai, false, now)
	if err != nil {
		t.Fatalf("TimeZoneDisplayName without zone names: %v", err)
	}
	if got != "GMT+08:00" {
		t.Fatalf("TimeZoneDisplayName = %q, want %q", got, "GMT+08:00")
	}

	df, err := NewDateTimeFormatFrom(src, loc, DateTimeFormatOptions{
		TimeZone:     "Asia/Shanghai",
		Year:         WidthNumeric,
		Month:        Width2Digit,
		Day:          Width2Digit,
		TimeZoneName: ZoneShort,
	})
	if err != nil {
		t.Fatalf("NewDateTimeFormatFrom without zone names: %v", err)
	}
	if out := df.Format(now); out != "01/15/2024, GMT+8" {
		t.Fatalf("DateTimeFormat.Format = %q, want %q", out, "01/15/2024, GMT+8")
	}

	// Corrupt zonenamesshared must still be rejected rather than silently swallowed.
	corrupt := corruptSource{full, MarkerZoneNamesShared, DataLocale{}, []byte("bad")}
	if _, err := TimeZoneDisplayName(corrupt, loc, shanghai, false, now); err == nil {
		t.Fatal("expected error for corrupt zonenamesshared, got nil")
	}
}

func TestMissingBreakDictionariesDegradeCleanly(t *testing.T) {
	full := NewFS(os.DirFS("data"))
	noDicts := omitSource{
		base: full,
		omit: func(m Marker) bool {
			return strings.HasPrefix(string(m), "brkitr/") && strings.HasSuffix(string(m), "dict")
		},
	}

	en := mustParse(t, "en-US")
	seg, err := NewSegmenterFrom(noDicts, en, SegmenterOptions{Granularity: GranularityWord})
	if err != nil {
		t.Fatalf("NewSegmenterFrom(en, word) without dictionaries: %v", err)
	}
	u16 := utf16.Encode([]rune("Hello, world!"))
	var words []string
	for _, s := range seg.Segment(u16).All() {
		if s.IsWordLike {
			words = append(words, string(utf16.Decode(u16[s.Index:s.End])))
		}
	}
	if got := strings.Join(words, "|"); got != "Hello|world" {
		t.Fatalf("en word segments = %q, want %q", got, "Hello|world")
	}

	// Without cjdict, CJK runs fall through to unhandledEngine, keeping each
	// dictionary run intact while preserving rule boundaries around it.
	zh := mustParse(t, "zh-CN")
	zhNoDict, err := NewSegmenterFrom(noDicts, zh, SegmenterOptions{Granularity: GranularityWord})
	if err != nil {
		t.Fatalf("NewSegmenterFrom(zh, word) without dictionaries: %v", err)
	}
	zhRunU16 := utf16.Encode([]rune("人工智能 测试"))
	var fallbackWords []string
	for _, s := range zhNoDict.Segment(zhRunU16).All() {
		if s.IsWordLike {
			fallbackWords = append(fallbackWords, string(utf16.Decode(zhRunU16[s.Index:s.End])))
		}
	}
	if got := strings.Join(fallbackWords, "|"); got != "人工智能|测试" {
		t.Fatalf("zh word segments without cjdict = %q, want %q", got, "人工智能|测试")
	}

	// Omitting only Southeast Asian dictionaries keeps cjdict working.
	cjOnly := omitSource{
		base: full,
		omit: func(m Marker) bool {
			switch m {
			case Marker("brkitr/thaidict"), Marker("brkitr/laodict"),
				Marker("brkitr/khmerdict"), Marker("brkitr/burmesedict"):
				return true
			}
			return false
		},
	}
	zhSeg, err := NewSegmenterFrom(cjOnly, zh, SegmenterOptions{Granularity: GranularityWord})
	if err != nil {
		t.Fatalf("NewSegmenterFrom(zh, word) with cjdict only: %v", err)
	}
	zhU16 := utf16.Encode([]rune("人工智能"))
	var zhWords []string
	for _, s := range zhSeg.Segment(zhU16).All() {
		if s.IsWordLike {
			zhWords = append(zhWords, string(utf16.Decode(zhU16[s.Index:s.End])))
		}
	}
	if got := strings.Join(zhWords, "|"); got != "人工|智能" {
		t.Fatalf("zh word segments = %q, want %q", got, "人工|智能")
	}

	// Corrupt dictionary bytes must still be rejected.
	corrupt := corruptSource{full, Marker("brkitr/cjdict"), DataLocale{}, []byte("bad")}
	if _, err := NewSegmenterFrom(corrupt, zh, SegmenterOptions{Granularity: GranularityWord}); err == nil {
		t.Fatal("expected error for corrupt cjdict, got nil")
	}
}
