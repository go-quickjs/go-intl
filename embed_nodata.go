//go:build gointl_nodata

package intl

import "github.com/go-quickjs/go-intl/internal/datapack"

// -tags gointl_nodata embeds no data: Embedded has none, and finds nothing
// (ErrNotFound), so data has to be given, through NewFS or NewPack, to
// anything that takes a Source. It is for a binary that carries the data
// apart from itself, and the smallest.

// embedded is the pack Embedded serves: an empty one.
func embedded() (string, error) { return datapack.Empty, nil }
