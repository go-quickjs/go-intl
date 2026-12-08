//go:build !gointl_zstd && !gointl_zstd_slim && !gointl_nodata

package intl

import _ "embed"

// The data directory is embedded packed into one file, data.pack, which
// internal/packgen writes, so that it is read where it lies: an embed.FS
// copies a file out on every read, and building a formatter reads a dozen.
// This is the default build. -tags gointl_zstd embeds it compressed,
// -tags gointl_zstd_slim embeds less of it, and -tags gointl_nodata none.
//
//go:embed data.pack
var embeddedPack string

// embedded is the pack Embedded serves.
func embedded() (string, error) { return embeddedPack, nil }
