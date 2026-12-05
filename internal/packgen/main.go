// Command packgen packs the data directory into the embedded packs the intl
// package builds from (see internal/datapack):
//
//   - data.pack: the full uncompressed pack (default build)
//
//   - data.pack.gz: the full pack, gzip-compressed (-tags gointl_gzip)
//
//   - data_slim.pack.gz: the slim pack, gzip-compressed (-tags gointl_slim)
//
//     go run ./internal/packgen
//
// Run it after any generator that writes under data/. A test fails while any
// pack does not match the directory.
package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-quickjs/go-intl/internal/datapack"
	"github.com/go-quickjs/go-intl/internal/writeset"
)

func main() {
	// A file a generator's failed run left staged or kept is not data.
	err := filepath.WalkDir("data", func(path string, d fs.DirEntry, err error) error {
		if err == nil && (strings.HasSuffix(path, writeset.StagedSuffix) || strings.HasSuffix(path, writeset.OldSuffix)) {
			return fmt.Errorf("%s is left from a generator run that failed; restore the data (git checkout -- data) and delete it", path)
		}
		return err
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "packgen:", err)
		os.Exit(1)
	}
	fsys := os.DirFS("data")
	pack, err := datapack.Build(fsys)
	if err != nil {
		fmt.Fprintln(os.Stderr, "packgen:", err)
		os.Exit(1)
	}
	packGZ, err := gzipBytes(pack)
	if err != nil {
		fmt.Fprintln(os.Stderr, "packgen:", err)
		os.Exit(1)
	}
	slim, err := datapack.BuildFiltered(fsys, datapack.SlimKeep)
	if err != nil {
		fmt.Fprintln(os.Stderr, "packgen:", err)
		os.Exit(1)
	}
	slimGZ, err := gzipBytes(slim)
	if err != nil {
		fmt.Fprintln(os.Stderr, "packgen:", err)
		os.Exit(1)
	}
	s := writeset.New()
	s.File("data.pack", pack)
	s.File("data.pack.gz", packGZ)
	s.File("data_slim.pack.gz", slimGZ)
	if err := s.Commit(); err != nil {
		fmt.Fprintln(os.Stderr, "packgen:", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "packgen: data.pack %d bytes, data.pack.gz %d bytes, data_slim.pack.gz %d bytes\n",
		len(pack), len(packGZ), len(slimGZ))
}

// gzipBytes compresses b with a deterministic gzip header so repeated runs
// reproduce the same bytes across machines and operating systems.
func gzipBytes(b []byte) ([]byte, error) {
	var buf bytes.Buffer
	w, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	w.Header.ModTime = time.Time{}
	w.Header.OS = 255
	if _, err := w.Write(b); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
