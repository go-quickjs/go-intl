//go:build gointl_zstd && !gointl_zstd_slim && !gointl_nodata

package intl

import (
	_ "embed"
	"fmt"
	"sync"
	"unsafe"

	"github.com/go-quickjs/go-intl/internal/zpack"
)

// -tags gointl_zstd embeds the data pack compressed, data.pack.zst, about
// 7.7 MiB where data.pack is 17.7 MiB. It is decompressed the first time
// Embedded is read, in some tens of milliseconds, and then held for the
// life of the process, read where it lies as the default build reads its
// own. It is the one data go-intl keeps at package level, and the price of
// the smaller binary.
//
//go:embed data.pack.zst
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
