package date

import "math"

// A Date is a Date object as V8 keeps one (JSDate): its time value, and the
// local time read through the offset cache whenever the value is set, which
// the getters of the local year to second answer from afterwards. The local
// time is taken apart into those fields the first time one is asked for,
// and kept so, in the word it was in: a Date is 24 bytes.
//
// Reading local time when the value is set asks the cache, and what the
// cache answers next depends on it (see cache.go), so an engine that is to
// answer as Node does makes and sets its Date objects here: new Date(t)
// followed by getTimezoneOffset() is two questions to the cache, not one.
//
// A Date is a plain value; it is not safe to set from one goroutine while
// another reads it.
type Date struct {
	value float64
	// env is V8's cache stamp: the Environment local was read in. A Date
	// read in another one reads its local fields again.
	env *Environment
	// local is the local time read when the value was set, in
	// milliseconds, until the first Local takes it apart: then the local
	// fields, packed (packLocal), with localPacked set. A local time is
	// within 2^54 of 0, so no unpacked one has localPacked's bit set but a
	// negative one, which is below it.
	local int64
}

// localPacked marks a Date's local word as its fields packed rather than
// its local time.
const localPacked = int64(1) << 62

// packLocal packs a Date's local fields, from the low end: the second (6
// bits), the minute (6), the hour (5), the weekday (3), the day (5), the
// month (4) and the year (20 bits, signed: local years lie within
// -271822 to 275760).
func packLocal(f Fields) int64 {
	return localPacked | (f.Year&0xfffff)<<29 | int64(f.Month)<<25 | int64(f.Day)<<20 |
		int64(f.Weekday)<<17 | int64(f.Hour)<<12 | int64(f.Minute)<<6 | int64(f.Second)
}

// unpackLocal is packLocal's fields again, the year sign-extended.
func unpackLocal(w int64) Fields {
	return Fields{Year: w << 15 >> 44, Month: int(w>>25) & 15, Day: int(w>>20) & 31,
		Weekday: int(w>>17) & 7, Hour: int(w>>12) & 31, Minute: int(w>>6) & 63, Second: int(w) & 63}
}

// NewDate is a Date object made with a time value, JSDate::New: the value
// clipped, and its local time read.
func (e *Environment) NewDate(t float64) *Date {
	d := new(Date)
	e.SetTime(d, t)
	return d
}

// SetTime sets a Date's time value, clipped, as V8 sets it (SetDateValue)
// from a value in UTC: it is setTime, and each of the setUTC methods once it
// has its value. It returns the value set.
func (e *Environment) SetTime(d *Date, t float64) float64 {
	d.value = TimeClip(t)
	d.env = e
	d.local = 0
	if !math.IsNaN(d.value) {
		d.local = int64(e.LocalTime(d.value))
	}
	return d.value
}

// SetLocalTime sets a Date's time value from a local time, as V8 sets it
// (SetLocalDateValue): the local time made a time value by UTC, and set. It
// is each of the set methods that take local fields, once it has its value.
// It returns the value set.
func (e *Environment) SetLocalTime(d *Date, local float64) float64 {
	return e.SetTime(d, e.UTC(local))
}

// Value is the Date's time value: getTime and valueOf.
func (d *Date) Value() float64 { return d.value }

// Local is the Date's local fields as V8's getters read them: the year to
// the second and the weekday as they were read when the value was set, read
// again only where it was set in another Environment. Millisecond is the
// time value's; V8 keeps no local millisecond, and its getMilliseconds reads
// LocalTime again. It is false for an invalid date.
func (e *Environment) Local(d *Date) (Fields, bool) {
	if math.IsNaN(d.value) {
		return Fields{}, false
	}
	if d.env != e {
		d.env = e
		d.local = int64(e.LocalTime(d.value))
	}
	var f Fields
	if d.local >= localPacked {
		f = unpackLocal(d.local)
	} else {
		f = BreakDown(float64(d.local))
		d.local = packLocal(f)
	}
	ms := int64(d.value) % msPerSecond
	if ms < 0 {
		ms += msPerSecond
	}
	f.Millisecond = int(ms)
	return f, true
}
