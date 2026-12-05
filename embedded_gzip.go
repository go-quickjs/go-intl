//go:build gointl_gzip && !gointl_slim && !gointl_nodata

package intl

import (
	_ "embed"
	"sync"
)

//go:embed data.pack.gz
var embeddedPackGZ []byte

// embeddedData decompresses data.pack.gz once on first use and returns the
// full pack, trading one-time decompression memory for a smaller binary.
var embeddedData = sync.OnceValue(func() string {
	return mustGunzip(embeddedPackGZ)
})
