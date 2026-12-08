package intl

import (
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/go-quickjs/go-intl/internal/datapack"
	"github.com/go-quickjs/go-intl/internal/zpack"
)

// The slim data is checked here in every build, over data.slim.pack.zst as
// a source, against the full data: what it keeps is the full data's, byte
// for byte, so every service that reads only that answers as the full
// build does, which the rest of the suite holds to Node and Chrome; and
// what it leaves out is answered as ICU answers without it.

// slimData is data.slim.pack.zst, decompressed.
func slimData(t *testing.T) string {
	t.Helper()
	z, err := os.ReadFile("data.slim.pack.zst")
	if err != nil {
		t.Fatal(err)
	}
	b, err := zpack.Decode(z)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// What the slim data leaves out, what it may leave out or make otherwise
// -- a locale's names, which with no names of its own are the root's, and
// so the file of another named in same.bin -- and what it makes otherwise
// for leaving them out (internal/slimgen).
var (
	slimRemoved = func(name string) bool {
		return strings.HasPrefix(name, "collation/") && name != "collation/und.bin" ||
			strings.HasPrefix(name, "brkitr/") && strings.HasSuffix(name, "dict.bin")
	}
	slimNames = func(name string) bool {
		dir, _ := path.Split(name)
		return dir == "names/" || dir == "zonenames/"
	}
	slimChanged = func(name string) bool {
		return slimNames(name) || slices.Contains([]string{
			"namesshared.bin", "zonenamesshared.bin", // the names left out
			"icutree-zone.bin", "icutree-lang.bin", "icutree-region.bin", "icutree-coll.bin",
			"collationtree.bin",     // the trees, of their roots alone
			"brkitr/boundaries.bin", // the root's dictionaries, none
			"available.bin",         // the locales each service has data for
			"values.bin",            // the collations Intl.supportedValuesOf lists
		}, name)
	}
)

// TestSlimDataIsTheFullDataLessWhatItLeavesOut holds data.slim.pack.zst to
// data/: every file is the full data's byte for byte, but those the filter
// leaves out, which are gone, and those that list or hold what it leaves
// out. It adds nothing.
func TestSlimDataIsTheFullDataLessWhatItLeavesOut(t *testing.T) {
	slim := slimData(t)
	names, ok := datapack.Names(slim)
	if !ok {
		t.Fatal("data.slim.pack.zst is not a data pack")
	}
	inSlim := map[string]bool{}
	for _, n := range names {
		inSlim[n] = true
	}
	full := os.DirFS("data")
	var kept, removed, changed int
	for _, name := range mustNames(t, full) {
		want, err := os.ReadFile("data/" + name)
		if err != nil {
			t.Fatal(err)
		}
		start, end, ok := datapack.Find(slim, name)
		switch {
		case slimRemoved(name):
			if ok {
				t.Errorf("%s is in the slim data", name)
			}
			removed++
		case !ok && slimNames(name):
			removed++
		case !ok:
			t.Errorf("%s is not in the slim data", name)
		case slim[start:end] == string(want):
			kept++
		case slimChanged(name):
			changed++
		default:
			t.Errorf("%s differs in the slim data", name)
		}
		delete(inSlim, name)
	}
	for name := range inSlim {
		t.Errorf("%s is in the slim data alone", name)
	}
	// What the filter leaves out is out: every dictionary and tailoring,
	// and all but a root's few of the names.
	gone := 0
	for _, name := range mustNames(t, full) {
		if slimRemoved(name) {
			gone++
		}
	}
	if gone < 100 {
		t.Errorf("%d dictionaries and tailorings left out, want every one", gone)
	}
	for _, pool := range []string{"namesshared.bin", "zonenamesshared.bin"} {
		want, err := os.ReadFile("data/" + pool)
		if err != nil {
			t.Fatal(err)
		}
		start, end, _ := datapack.Find(slim, pool)
		if end-start > len(want)/20 {
			t.Errorf("%s: %d bytes of %d: the slim data keeps the names it leaves out", pool, end-start, len(want))
		}
	}
	t.Logf("%d files the full data's, %d removed, %d changed", kept, removed, changed)
}

// mustNames is every file under fsys, by its slash-separated name.
func mustNames(t *testing.T, fsys fs.FS) []string {
	t.Helper()
	var names []string
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			names = append(names, p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(names) < 1000 {
		t.Fatalf("data/ has %d files", len(names))
	}
	return names
}

// What the slim data answers where it has less, as ICU answers without the
// bundles it leaves out, in English with en-US the default.
func TestSlimAnswers(t *testing.T) {
	slim, err := NewPack(slimData(t))
	if err != nil {
		t.Fatal(err)
	}
	en := mustLocale(t, "en-US")
	src := WithDefaultLocale(slim, en)
	when := time.UnixMilli(1704467045000) // 2024-01-05T15:04:05Z

	// A zone is named by its offset in the root's GMT format, and its
	// generic name by its region's code.
	for _, c := range []struct {
		tag  string
		zone ZoneStyle
		want string
	}{
		{"en", ZoneShort, "4 PM GMT+1"},
		{"en", ZoneLong, "4 PM GMT+01:00"},
		{"de", ZoneShort, "16 Uhr GMT+1"},
		{"de", ZoneLong, "16 Uhr GMT+01:00"},
		{"de", ZoneLongGeneric, "16 Uhr DE"},
	} {
		f, err := NewDateTimeFormatFrom(src, mustLocale(t, c.tag), DateTimeFormatOptions{
			TimeZone: "Europe/Berlin", Hour: WidthNumeric, TimeZoneName: c.zone})
		if err != nil {
			t.Fatal(err)
		}
		if got := f.Format(when); got != c.want {
			t.Errorf("%s %v: %q, want %q", c.tag, c.zone, got, c.want)
		}
	}

	// A language, a region and a script are named by their codes; a
	// currency, whose names numbers write, by its name.
	for _, c := range []struct {
		kind       DisplayKind
		code, want string
		named      bool
	}{
		// ICU's UDISPCTX_SUBSTITUTE, which V8 asks for by the code
		// fallback, writes a language with no name as a name of its codes.
		{DisplayLanguage, "de", "de", true},
		{DisplayLanguage, "de-AT", "de (AT)", true},
		{DisplayRegion, "FR", "FR", false},
		{DisplayScript, "Latn", "Latn", false},
		{DisplayCurrency, "EUR", "Euro", true},
	} {
		d, err := NewDisplayNamesFrom(src, en, DisplayNamesOptions{Kind: c.kind})
		if err != nil {
			t.Fatal(err)
		}
		if got, named := d.Of(c.code); got != c.want || named != c.named {
			t.Errorf("%v %s: %q, %v, want %q, %v", c.kind, c.code, got, named, c.want, c.named)
		}
		// With no fallback, what has no name has none: undefined.
		d, err = NewDisplayNamesFrom(src, en, DisplayNamesOptions{Kind: c.kind, Fallback: FallbackNone})
		if err != nil {
			t.Fatal(err)
		}
		if got, named := d.Of(c.code); named != (c.kind == DisplayCurrency) || !named && got != "" {
			t.Errorf("%v %s with no fallback: %q, %v", c.kind, c.code, got, named)
		}
	}

	// No locale has a tailoring: Swedish sorts ö before z, as the root
	// does, and a request for it resolves to the default.
	sv, err := NewCollatorFrom(src, mustLocale(t, "sv"), CollatorOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got := sv.Compare("ö", "z"); got != -1 {
		t.Errorf("sv: Compare(ö, z) = %d, want -1", got)
	}
	m, err := NewLocaleMatcher(src, ServiceCollator)
	if err != nil {
		t.Fatal(err)
	}
	if got := m.Resolve([]Locale{mustLocale(t, "sv")}, BestFit, en); got.String() != "en-US" {
		t.Errorf("a Collator for sv resolves to %s, want en-US", got)
	}
	if got := m.Locales(); len(got) != 0 {
		t.Errorf("a Collator is available in %q", got)
	}

	// Thai has no dictionary: a run of it is one word.
	s, err := NewSegmenterFrom(src, mustLocale(t, "th"), SegmenterOptions{Granularity: GranularityWord})
	if err != nil {
		t.Fatal(err)
	}
	var starts []int
	for _, seg := range s.Segment(utf16.Encode([]rune("ภาษาไทยง่ายนิดเดียว"))).All() {
		starts = append(starts, seg.Index)
	}
	if !slices.Equal(starts, []int{0}) {
		t.Errorf("Thai words start at %v, want [0]", starts)
	}

	// And what it keeps answers as the full data does.
	nf, err := NewNumberFormatFrom(src, mustLocale(t, "de"), NumberFormatOptions{
		Style: StyleCurrency, Currency: "EUR", CurrencyDisplay: CurrencyName})
	if err != nil {
		t.Fatal(err)
	}
	if got := nf.Format(2); got != "2,00 Euro" {
		t.Errorf("de: %q, want 2,00 Euro", got)
	}
}

func mustLocale(t *testing.T, tag string) Locale {
	t.Helper()
	l, err := ParseLocale(tag)
	if err != nil {
		t.Fatal(err)
	}
	return l
}
