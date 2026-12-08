//go:build !gointl_zstd_slim && !gointl_nodata

package buildtag

// Slim reports whether the build embeds the slim data, which leaves out
// time zones', languages' and regions' names, collation tailorings and the
// break dictionaries (-tags gointl_zstd_slim).
const Slim = false

// NoData reports whether the build embeds no data (-tags gointl_nodata).
const NoData = false
