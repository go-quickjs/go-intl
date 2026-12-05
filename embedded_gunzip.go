//go:build (gointl_gzip || gointl_slim) && !gointl_nodata

package intl

import (
	"bytes"
	"compress/gzip"
	"io"
)

func mustGunzip(gz []byte) string {
	r, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		panic("intl: corrupt embedded pack: " + err.Error())
	}
	defer r.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		panic("intl: corrupt embedded pack: " + err.Error())
	}
	return string(b)
}
