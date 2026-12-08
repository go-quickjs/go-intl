// Package chrome answers as a version of Chrome's Intl does: with the data
// its ICU carries, an overlay of the intl package's own (intl.NewOverlay),
// and the divergences its V8 answers in.
//
//	p, err := chrome.ForVersion("155.0.8059.84")
//	f, err := intl.NewDateTimeFormatFrom(p.Source, loc,
//		intl.DateTimeFormatOptions{Compat: p.Compat})
//
// Every stable Chrome for Windows from 140 is known, each by the ICU it
// builds with: Chromium's copy of ICU at the commit its DEPS pins, whose
// sources Chrome builds its data from through a data filter that leaves out
// much of what Node carries -- the names of most currencies and units, whole
// languages' data -- and patches in a little of its own. The data is made
// from those sources (internal/chromegen), and every profile is held to what
// a Chrome for Testing build of its ICU answers (testdata/chrome).
//
// A Chrome makes the language it runs in ICU's default locale, whose data
// ICU reads for a locale it has none for -- and Chrome's data leaves many
// out: Akan has dates but no zone or region names, so a Chrome running in
// English writes "Eastern Standard Time" for it and one running in Korean
// the Korean name. A profile's Source answers with the host's default
// locale, as the intl package's data does; a Chrome of another language is
// the profile with that one given:
//
//	src := intl.WithDefaultLocale(p.Source, ko)
//
// A request for a locale the Chrome has no data for at all resolves to its
// language as well, which a host makes with an intl.LocaleMatcher given it
// as the default. The recordings were all made in en-US.
//
// A profile is an overlay of the intl package's full data, and a build
// that embeds less of it (-tags gointl_zstd_slim) or none
// (-tags gointl_nodata) has none to give: ForVersion says so.
package chrome

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	intl "github.com/go-quickjs/go-intl"
	"github.com/go-quickjs/go-intl/internal/buildtag"
)

// A Profile is one Chrome's Intl.
type Profile struct {
	// Version is the Chrome version, "155.0.8059.84", and ICU the
	// chromium/deps/icu commit it builds with.
	Version, ICU string
	// Source is the data its ICU carries.
	Source intl.Source
	// Compat is the divergences its V8 answers in.
	Compat intl.Compat
}

// ForVersion is the profile of a Chrome version: a full one,
// "155.0.8059.84", or the start of one, "155" or "155.0.8059", which names
// the newest version known that it starts.
func ForVersion(version string) (Profile, error) {
	if !buildtag.Full {
		return Profile{}, errors.New("chrome: a profile is an overlay of the full data, which this build does not embed")
	}
	// versions.txt is read where it lies, a line at a time: the version,
	// the ICU pin and the overlay, separated by spaces.
	var found [3]string
	prefix := version + "."
	for rest := strings.TrimSpace(versions); rest != ""; {
		var line string
		line, rest, _ = strings.Cut(rest, "\n")
		v, after, ok := strings.Cut(line, " ")
		pin, overlay, ok2 := strings.Cut(after, " ")
		if !ok || !ok2 || v == "" || pin == "" || overlay == "" || strings.Contains(overlay, " ") {
			return Profile{}, fmt.Errorf("chrome: versions.txt: %q", line)
		}
		if (v == version || strings.HasPrefix(v, prefix)) && (found[0] == "" || newer(v, found[0])) {
			found = [3]string{v, pin, overlay}
		}
	}
	if found[0] == "" {
		return Profile{}, fmt.Errorf("chrome: no Chrome %s is known", version)
	}
	// The overlay is of the newer Chromes' data, laid over the intl
	// package's.
	names := chain()
	at := -1
	for i, name := range names {
		if name == found[2] {
			at = i
		}
	}
	if at < 0 {
		return Profile{}, fmt.Errorf("chrome: the data of Chrome %s, %s, is missing", found[0], found[2])
	}
	var src intl.Source = intl.Embedded
	for _, name := range names[:at+1] {
		pack, ok := packOf(name)
		if !ok {
			return Profile{}, fmt.Errorf("chrome: the data %s is missing", name)
		}
		overlay, err := intl.NewPack(pack)
		if err != nil {
			return Profile{}, fmt.Errorf("chrome: %s: %w", name, err)
		}
		if src, err = intl.NewOverlay(src, overlay); err != nil {
			return Profile{}, fmt.Errorf("chrome: %s: %w", name, err)
		}
	}
	major, err := majorOf(found[0])
	if err != nil {
		return Profile{}, err
	}
	return Profile{Version: found[0], ICU: found[1], Source: src, Compat: compatOf(major, found[1])}, nil
}

// newer reports whether version a comes after b, number by number.
func newer(a, b string) bool {
	for a != "" && b != "" {
		var x, y string
		x, a, _ = strings.Cut(a, ".")
		y, b, _ = strings.Cut(b, ".")
		m, _ := strconv.Atoi(x)
		n, _ := strconv.Atoi(y)
		if m != n {
			return m > n
		}
	}
	return a != ""
}

func majorOf(version string) (int, error) {
	first, _, _ := strings.Cut(version, ".")
	major, err := strconv.Atoi(first)
	if err != nil {
		return 0, fmt.Errorf("chrome: the version %q", version)
	}
	return major, nil
}

// standardFrom are the divergences of Node's that Chrome answers as the
// standard does, and the first Chrome that does; 0 is every Chrome. Each was
// found by asking a Chrome for Testing build of each ICU pin what Node and
// the standard disagree on (testdata/chrome).
var standardFrom = []struct {
	flag  intl.Compat
	first int
}{
	// Chrome's data filter keeps the names of the currencies it lists.
	{intl.CurrencyNames, 0},
	{intl.PlainValueZone, 148},
	// Chrome's temporal_rs takes the standard's fixes Node's predates.
	{intl.RoundingWindow, 150},
	{intl.RepeatedMidnight, 150},
	{intl.SubdivisionHourCycles, 155},
	// V8 15.5 reads "Y" for the year resolvedOptions reports.
	{intl.WeekYearOmitted, 155},
	// V8 15.6 keeps a date's offset in milliseconds.
	{intl.WholeMinuteOffset, 156},
	// ixdtf 0.6.7 reads annotations without looking ahead.
	{intl.AnnotationLookahead, 158},
}

// browserFrom are Chrome's divergences that Node does not share, and the
// first Chrome that answers so.
var browserFrom = []struct {
	flag  intl.Compat
	first int
}{
	{intl.ThinSpace, 148},
	// Every pin patches the Khmer break engine (khmer-dictbe.patch).
	{intl.KhmerCombining, 0},
}

// noISOEraRules are the ICU pins whose data gives the ISO 8601 calendar no
// era rules, as ICU 78's does; Chromium patches them in from 3859e64eed.
// Over such data, the V8 of Chrome 148 on writes no ISO month names.
var noISOEraRules = map[string]bool{
	"ff7995a708a10ab44db101358083c7f74752da9f": true,
}

// compatOf is the divergences a Chrome answers in, by its version and its
// ICU pin: Node's, but for those it answers as the standard does, and its
// own.
func compatOf(major int, pin string) intl.Compat {
	c := intl.NodeICU
	// Chrome 142's V8 summed a duration's fractions of a second exactly.
	if major < 146 {
		c &^= intl.DurationOverflow
	}
	for _, s := range standardFrom {
		if major >= s.first {
			c &^= s.flag
		}
	}
	for _, b := range browserFrom {
		if major >= b.first {
			c |= b.flag
		}
	}
	if major >= 148 && noISOEraRules[pin] {
		c |= intl.ISOMonthNames
	}
	// Chrome 148 is the first over ICU 78.
	if major < 148 {
		c |= intl.AmeteMihretExtendedYear
	}
	// V8 14.4 compares the base names minimize makes, not their lengths;
	// Chrome 144 ships Temporal, and with it V8's parts read Replace202F.
	if major < 144 {
		c |= intl.MinimizeLength | intl.NarrowSpaceParts
	}
	// Chrome 143 is the first over ICU 77, past ICU 76's pattern generator.
	if major < 143 {
		c |= intl.HourCycleStyleTimes
	}
	return c
}
