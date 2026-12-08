//go:build gointl_zstd_slim && !gointl_nodata

package intl

import (
	_ "embed"
	"fmt"
	"sync"
	"unsafe"

	"github.com/go-quickjs/go-intl/internal/zpack"
)

// -tags gointl_zstd_slim embeds data.slim.pack.zst, 2.6 MiB: the data made from
// the same sources through a filter that leaves out the names of time
// zones, languages, regions and scripts, the collation tailorings and the
// break dictionaries, as ICU's own data can be built (internal/slimgen).
// It answers as ICU does without them. Zones are named by their offsets,
// "GMT+1"; Intl.DisplayNames names languages, regions and scripts by their
// codes; every locale sorts as the root does; and Thai, Lao, Khmer,
// Burmese, Chinese and Japanese break into words by the rules alone.
// Everything else answers as the default build does, from the same data.
// It is compressed as gointl_zstd's is, and inflated the same way, the
// first time Embedded is read.
//
//go:embed data.slim.pack.zst
var compressedPack string

// embedded is the pack Embedded serves, decompressed once.
var embedded = sync.OnceValues(func() (string, error) {
	pack, err := zpack.Decode(unsafe.Slice(unsafe.StringData(compressedPack), len(compressedPack)))
	if err != nil {
		return "", fmt.Errorf("intl: the embedded data: %w", err)
	}
	// Never written again, so read in place as a string.
	return unsafe.String(unsafe.SliceData(pack), len(pack)), nil
})
