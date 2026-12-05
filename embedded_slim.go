//go:build gointl_slim && !gointl_nodata

package intl

import (
	_ "embed"
	"sync"
)

//go:embed data_slim.pack.gz
var embeddedSlimPackGZ []byte

// embeddedData decompresses data_slim.pack.gz once on first use and returns
// the slim pack (see internal/datapack.SlimKeep).
var embeddedData = sync.OnceValue(func() string {
	return mustGunzip(embeddedSlimPackGZ)
})
