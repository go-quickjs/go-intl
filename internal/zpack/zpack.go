// Package zpack compresses the data pack for the gointl_zstd build, and
// reads it back. It is zstd at its best level, through klauspost/compress,
// the one dependency go-intl takes, and only this package and the build
// that asks for it import it. When the standard library has a zstd of its
// own, this is the file that changes.
package zpack

import (
	"fmt"

	"github.com/klauspost/compress/zstd"
)

// window is the encoder's window, the default: a larger one makes the pack
// no smaller.
const window = 8 << 20

// maxPack is the largest pack Decode reads. The frame is one segment, whose
// window is the whole pack, so the decoder is allowed one that large: four
// times what data.pack is now, and less than the 128 MiB zstd's own
// command line allows by default.
const maxPack = 64 << 20

// Encode compresses a pack. The same pack, compressed by the same version of
// klauspost/compress, is the same bytes, which regen holds the committed
// file to.
func Encode(pack []byte) ([]byte, error) {
	e, err := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedBestCompression),
		zstd.WithWindowSize(window), zstd.WithEncoderConcurrency(1), zstd.WithSingleSegment(true))
	if err != nil {
		return nil, err
	}
	defer e.Close()
	return e.EncodeAll(pack, nil), nil
}

// Decode decompresses what Encode made, checking its checksum.
func Decode(z []byte) ([]byte, error) {
	d, err := zstd.NewReader(nil, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxWindow(maxPack), zstd.WithDecoderMaxMemory(maxPack))
	if err != nil {
		return nil, err
	}
	defer d.Close()
	out, err := d.DecodeAll(z, nil)
	if err != nil {
		return nil, fmt.Errorf("zpack: %w", err)
	}
	return out, nil
}
