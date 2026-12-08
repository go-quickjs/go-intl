package date

import "strings"

// ParseASCII is Parse for a string of ASCII text, as an engine that keeps
// such strings as bytes holds them: the same time value for every string.
// The forms Date's own methods write with a four-digit year -- ECMA-262's
// date ("2026-09-25"), its UTC date-time to the second or the millisecond
// ("2026-09-25T12:00:00Z", "2026-09-25T12:00:00.000Z"), toUTCString's
// ("Fri, 25 Sep 2026 12:00:00 GMT") and toString's with its offset and an
// optional zone name ("Fri Sep 25 2026 08:00:00 GMT-0400 (EDT)") -- are read
// from their fixed fields; any other text, or a field out of its range, is
// read by Parse, from the text widened to UTF-16. s must be ASCII: a string
// with other characters is Parse's to read.
func (e *Environment) ParseASCII(s string) float64 {
	if v, ok := parseFixedISO(s); ok {
		return v
	}
	if v, ok := parseFixedGMT(s); ok {
		return v
	}
	var buf [128]uint16
	u := buf[:0]
	if len(s) > len(buf) {
		u = make([]uint16, 0, len(s))
	}
	for i := 0; i < len(s); i++ {
		u = append(u, uint16(s[i]))
	}
	return e.Parse(u)
}

// asciiPair is the number the two decimal digits at s[i:] spell, or -1.
func asciiPair(s string, i int) int {
	x, y := s[i]-'0', s[i+1]-'0'
	if x > 9 || y > 9 {
		return -1
	}
	return int(x)*10 + int(y)
}

// parseFixedISO reads ECMA-262's date and UTC date-time forms with a
// four-digit year: YYYY-MM-DD, YYYY-MM-DDTHH:mm:ssZ and
// YYYY-MM-DDTHH:mm:ss.sssZ. A day past the end of a short month rolls into
// the next, as MakeDay has it; an hour of 24 and every other form are
// Parse's.
func parseFixedISO(s string) (float64, bool) {
	if len(s) != 10 && len(s) != 20 && len(s) != 24 || s[4] != '-' || s[7] != '-' ||
		len(s) > 10 && (s[10] != 'T' || s[13] != ':' || s[16] != ':' || s[len(s)-1] != 'Z') {
		return 0, false
	}
	century, year, month, day := asciiPair(s, 0), asciiPair(s, 2), asciiPair(s, 5), asciiPair(s, 8)
	if century < 0 || year < 0 || month < 1 || month > 12 || day < 1 || day > 31 {
		return 0, false
	}
	d := fixedMidnight(century*100+year, month, day)
	if len(s) == 10 {
		return d, true
	}
	hour, minute, second := asciiPair(s, 11), asciiPair(s, 14), asciiPair(s, 17)
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 || second < 0 || second > 59 {
		return 0, false
	}
	ms := 0
	if len(s) == 24 {
		frac, last := asciiPair(s, 20), s[22]-'0'
		if s[19] != '.' || frac < 0 || last > 9 {
			return 0, false
		}
		ms = frac*10 + int(last)
	}
	return d + float64(((hour*60+minute)*60+second)*1000+ms), true
}

// parseFixedGMT reads the two English forms with an explicit offset that
// Date writes with a four-digit year from 100 on: toUTCString's
// "Www, DD Mmm YYYY HH:mm:ss GMT", and toString's
// "Www Mmm DD YYYY HH:mm:ss GMT+hhmm", which may be followed by one
// parenthesized name with no parenthesis in it, which Parse ignores. The
// weekday's name is checked for being one, not for being the date's, as
// Parse checks it. Years below 100, which Parse may read otherwise, other
// spellings and anything more are Parse's.
func parseFixedGMT(s string) (float64, bool) {
	if len(s) < 29 || len(s) > 128 {
		return 0, false
	}
	var yearAt, dayAt, monthAt, offset int
	switch {
	case len(s) == 29 && s[3:5] == ", " && s[7] == ' ' && s[11] == ' ' && s[25:] == " GMT":
		yearAt, dayAt, monthAt = 12, 5, 8
	case len(s) >= 33 && s[3] == ' ' && s[7] == ' ' && s[10] == ' ' && s[24:28] == " GMT" && (s[28] == '+' || s[28] == '-'):
		yearAt, dayAt, monthAt = 11, 8, 4
		h, m := asciiPair(s, 29), asciiPair(s, 31)
		if h < 0 || h > 23 || m < 0 || m > 59 {
			return 0, false
		}
		offset = h*60 + m
		if s[28] == '-' {
			offset = -offset
		}
		if len(s) > 33 && (len(s) < 36 || s[33:35] != " (" || s[len(s)-1] != ')' ||
			strings.ContainsAny(s[35:len(s)-1], "()")) {
			return 0, false
		}
	default:
		return 0, false
	}
	switch s[:3] {
	case "Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat":
	default:
		return 0, false
	}
	month := 0
	for i, name := range shortMonths {
		if s[monthAt:monthAt+3] == name {
			month = i + 1
			break
		}
	}
	century, year, day := asciiPair(s, yearAt), asciiPair(s, yearAt+2), asciiPair(s, dayAt)
	i := yearAt + 5
	if month == 0 || century < 1 || year < 0 || day < 1 || day > 31 || s[i-1] != ' ' || s[i+2] != ':' || s[i+5] != ':' {
		return 0, false
	}
	h, m, sec := asciiPair(s, i), asciiPair(s, i+3), asciiPair(s, i+6)
	if h < 0 || h > 23 || m < 0 || m > 59 || sec < 0 || sec > 59 {
		return 0, false
	}
	return fixedMidnight(century*100+year, month, day) + float64(((h*60+m-offset)*60+sec)*1000), true
}

// fixedMidnight is MakeDate(MakeDay(year, month-1, day), 0) for a year from
// 0 to 9999, a month from 1 to 12 and a day from 1 to 31: the days counted
// from March 1 of year -400, so that a leap day falls at a year's end, in
// unsigned arithmetic. The Unix epoch is day 865,565 of that count. A day
// past the end of a short month rolls into the next as MakeDay's does, and
// every such time value is exact in a float64.
func fixedMidnight(year, month, day int) float64 {
	y, m := uint32(year+400), uint32(month)
	if m <= 2 {
		y--
		m += 12
	}
	days := 365*y + y/4 - y/100 + y/400 + (153*(m-3)+2)/5
	return float64(int64(int(days)+day-1-865565) * msPerDay)
}
