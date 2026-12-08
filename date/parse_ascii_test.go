package date

import (
	"fmt"
	"math"
	"testing"
	"unicode/utf16"

	intl "github.com/go-quickjs/go-intl"
)

func zoneEnv(t *testing.T, zone string) *Environment {
	t.Helper()
	tz, err := intl.LoadTimeZone(intl.Embedded, zone)
	if err != nil {
		t.Fatal(err)
	}
	e, err := New(Options{TimeZone: tz})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// ParseASCII gives what Parse gives, bit for bit, for the forms it reads
// itself, at the calendar's edges and with every ASCII byte put at each
// position of them, and for the forms it leaves to Parse.
func TestParseASCIIMatchesParse(t *testing.T) {
	t.Parallel()
	e := zoneEnv(t, "America/New_York")
	check := func(text string) {
		t.Helper()
		got, want := e.ParseASCII(text), e.Parse(utf16.Encode([]rune(text)))
		if math.Float64bits(got) != math.Float64bits(want) && !(math.IsNaN(got) && math.IsNaN(want)) {
			t.Fatalf("%q: got %v, want %v", text, got, want)
		}
	}
	for _, text := range []string{
		"0000-01-01", "0099-12-31T23:59:59Z", "9999-12-31T23:59:59.999Z",
		"1900-02-29", "2000-02-29", "1970-01-01T00:00:00.000Z", "2026-04-31T24:00:00Z",
		"2026-12-05T13:37:00+02:30", "+010000-01-01T00:00:00Z", "2026-12-05T13:37:00",
		"Mon Feb 29 2000 23:59:59 GMT-0030 (", "Mon Feb 29 2000 23:59:59 GMT-0030 ()",
		"Mon Feb 29 2000 23:59:59 GMT-0030 (x", "Mon Feb 29 2000 23:59:59 GMT-0030 ((x)",
		"", "x", "2026", "Thu, 01 Jan 1970 00:00:00 UTC",
	} {
		check(text)
	}
	for _, month := range shortMonths {
		for _, year := range []int{0, 49, 50, 99, 100, 101, 999, 1900, 2000, 9999} {
			check(fmt.Sprintf("Mon, 31 %s %04d 23:59:59 GMT", month, year))
			for _, zone := range []string{"+0545", "-0030 (Local)", "+0000 (a) 123 (b)", "-2359", "+2400", "+0000 (\x7f)"} {
				check(fmt.Sprintf("Sun %s 01 %04d 00:00:00 GMT%s", month, year, zone))
			}
		}
	}
	for _, text := range []string{"2024-02-29", "1969-12-31T23:59:59Z", "2000-02-29T12:34:56.789Z",
		"Thu, 01 Jan 1970 00:00:00 GMT", "Mon Feb 29 2000 23:59:59 GMT-0030 (Local Time)",
		"Sun Dec 31 0099 01:02:03 GMT+0530"} {
		for i := range text {
			for b := byte(0); b < 128; b++ {
				check(text[:i] + string(b) + text[i+1:])
			}
		}
	}
	long := "Sun Dec 31 2000 01:02:03 GMT+0530 (" + string(make([]byte, 120)) + ")"
	check(long)
}

// fixedMidnight is MakeDay's day for every month of every four-digit year,
// a day past a short month's end rolled into the next.
func TestFixedMidnightMatchesMakeDay(t *testing.T) {
	t.Parallel()
	for year := 0; year < 10000; year++ {
		for month := 1; month <= 12; month++ {
			for _, day := range [...]int{1, 28, 29, 30, 31} {
				want := MakeDate(MakeDay(float64(year), float64(month-1), float64(day)), 0)
				if got := fixedMidnight(year, month, day); got != want {
					t.Fatalf("%04d-%02d-%02d: got %g, want %g", year, month, day, got, want)
				}
			}
		}
	}
}

// AppendUTCString appends UTCString's text to what it is given.
func TestAppendUTCString(t *testing.T) {
	t.Parallel()
	check := func(ms float64) {
		t.Helper()
		got := string(AppendUTCString([]byte("x"), ms))
		if want := "x" + UTCString(ms); got != want {
			t.Fatalf("%v: got %q, want %q", ms, got, want)
		}
		if n := len(got) - 1; n > 32 || !math.IsNaN(ms) && ms >= -62167219200000 && ms < 253402300800000 && n != 29 {
			t.Fatalf("%v: %d bytes", ms, n)
		}
	}
	for _, ms := range []float64{math.NaN(), -8.64e15, 8.64e15, -1, 0, 1} {
		check(ms)
	}
	for _, year := range []float64{-271821, -1, 0, 1, 99, 100, 1900, 2000, 9999, 10000, 275760} {
		for month := range 12 {
			ms := MakeDate(MakeDay(year, float64(month), 1), 0)
			if ms < -8.64e15 || ms > 8.64e15 {
				continue
			}
			check(ms)
			check(ms + 45296789)
		}
	}
}

// refDate is a Date as it was kept before its local time was packed: the
// fields taken apart when the value is set.
type refDate struct {
	value float64
	env   *Environment
	local Fields
}

func (d *refDate) set(e *Environment, t float64) {
	d.value = TimeClip(t)
	d.env = e
	if !math.IsNaN(d.value) {
		d.local = BreakDown(e.LocalTime(d.value))
	}
}

func (d *refDate) fields(e *Environment) (Fields, bool) {
	if math.IsNaN(d.value) {
		return Fields{}, false
	}
	if d.env != e {
		d.env = e
		d.local = BreakDown(e.LocalTime(d.value))
	}
	f := d.local
	f.Millisecond = BreakDown(d.value).Millisecond
	return f, true
}

// A Date answers its local fields as before they were packed, across zones
// whose offsets are not whole hours, the Environment changing between
// reads, and at TimeClip's limits; each read asks the offset cache what the
// old one asked, in the same order, so that two Environments made alike
// answer the same throughout.
func TestDatePackedLocalFields(t *testing.T) {
	t.Parallel()
	zones := []string{"America/New_York", "Asia/Kathmandu"}
	var envs, refs []*Environment
	for _, z := range zones {
		envs = append(envs, zoneEnv(t, z))
		refs = append(refs, zoneEnv(t, z))
	}
	var d Date
	var ref refDate
	for _, stamp := range []float64{-8.64e15, -2208988800123, -1, 0, 1710053999999, 1710054000000, 8.64e15, math.NaN(), 42, -62198755200000} {
		envs[0].SetTime(&d, stamp)
		ref.set(refs[0], stamp)
		for _, k := range []int{0, 1, 1, 0, 0} {
			got, ok := envs[k].Local(&d)
			want, valid := ref.fields(refs[k])
			if ok != valid || got != want {
				t.Fatalf("local fields of %g in %s: got %+v (%t), want %+v (%t)", stamp, zones[k], got, ok, want, valid)
			}
		}
	}
}
