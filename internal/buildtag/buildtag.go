// Package buildtag says which of go-intl's data the build embeds, as its
// tags chose: the full data by default or with gointl_zstd (Full), less of
// it with gointl_zstd_slim (Slim), or none with gointl_nodata (NoData).
package buildtag

// Full reports whether the build embeds the full data.
const Full = !Slim && !NoData

// NeedsFull skips a test of what only the full data has, which it names:
// "time zone names", "collation tailorings".
func NeedsFull(t interface {
	Helper()
	Skipf(string, ...any)
}, what string) {
	if !Full {
		t.Helper()
		t.Skipf("this build embeds no %s", what)
	}
}
