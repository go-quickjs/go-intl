//go:build !gointl_gzip && !gointl_slim && !gointl_nodata

package intl

import _ "embed"

// The data directory is embedded packed into one file, data.pack, which
// internal/packgen writes, so that it is read where it lies: an embed.FS
// copies a file out on every read, and building a formatter reads a dozen.
//
//go:embed data.pack
var embeddedPack string

func embeddedData() string { return embeddedPack }
