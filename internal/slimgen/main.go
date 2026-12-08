// Command slimgen writes data.slim.pack.zst, which the gointl_zstd_slim build
// embeds: the intl package's data made from the same ICU 78.3 sources and
// time zone update, through a data filter, filter.json, that leaves out
// what is largest and fewest programs read:
//
//   - the zone tree but its root: the names of time zones, 3.9 MiB, which
//     are then written by their offsets, "GMT+1";
//   - the language and region trees but their roots: the names
//     Intl.DisplayNames gives languages, regions and scripts, 3.3 MiB;
//   - the collation tree but its root: each language's tailoring of the
//     collation order, 1.1 MiB, which then sorts as the root does;
//   - the root's break dictionaries, 3.0 MiB: Thai, Lao, Khmer, Burmese,
//     Chinese and Japanese text then breaks into words by the rules alone.
//
// It is what ICU itself answers with those bundles left out of its data,
// as a browser's build leaves out others, made the way the chrome
// package's data is (internal/profilegen), and so its answers are held to
// what the same code answers over a Chrome's filtered data.
//
//	go run ./internal/slimgen [-cache dir]
//
// The cache is regen's: -cache, else $GO_INTL_SOURCES, else the user cache
// directory's go-intl-sources. regen runs slimgen after packgen, and is the
// way to run it; run it from the repository root, after the package's own
// data is current.
package main

import (
	"archive/zip"
	_ "embed"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/go-quickjs/go-intl/internal/datapack"
	"github.com/go-quickjs/go-intl/internal/writeset"
	"github.com/go-quickjs/go-intl/internal/zpack"
)

//go:embed filter.json
var filter []byte

// unfiltered are the files of the package's data that generators which do
// not read ICU's data sources write, and profilegen does not run: likely
// subtags and parent locales (localegen), normalization (normgen),
// Unicode's properties (propgen), Temporal's calendars and zones
// (temporalgen) and the valid regions. Made from the sources with no
// filter, slimgen's data is the package's own byte for byte with these.
var unfiltered = []string{
	"likelysubtags.bin", "normalization.bin", "parentlocales.bin", "properties.bin",
	"temporalcalendars.bin", "temporalzones.bin", "validregions.bin",
}

// The inputs, as regen keeps them in its cache.
const (
	dataZip    = "icu4c-78.3-data.zip"
	sourcesTgz = "icu4c-78.3-sources.tgz"
	exportZip  = "icu4x-icuexportdata-78.3.zip"
	ucdDir     = "ucd-17.0.0"
	tzDir      = "icu-tz-2026c"
)

func main() {
	// GO_INTL_SOURCES names the cache where no -cache does, for a run
	// that cannot be given flags: go generate's.
	defaultCache := os.Getenv("GO_INTL_SOURCES")
	if defaultCache == "" {
		defaultCache = "go-intl-sources"
		if dir, err := os.UserCacheDir(); err == nil {
			defaultCache = filepath.Join(dir, "go-intl-sources")
		}
	}
	cache := flag.String("cache", defaultCache, "where the sources are kept")
	flag.Parse()
	if err := run(*cache); err != nil {
		fmt.Fprintln(os.Stderr, "slimgen:", err)
		os.Exit(1)
	}
}

func run(cache string) error {
	if _, err := os.Stat("data.pack"); err != nil {
		return fmt.Errorf("run from go-intl's repository root: %w", err)
	}
	for _, name := range []string{dataZip, sourcesTgz, exportZip, ucdDir, tzDir} {
		if _, err := os.Stat(filepath.Join(cache, name)); err != nil {
			return fmt.Errorf("%s is not in the cache %s: run go run ./internal/regen -cache %s, which fetches it and then runs slimgen",
				name, cache, cache)
		}
	}
	// The tree profilegen reads: ICU 78.3's data sources with the time
	// zone update's files over theirs, as the package's own data is made
	// from, and the filter.
	slim := filepath.Join(cache, "slim")
	tree := filepath.Join(slim, "tree")
	if err := os.RemoveAll(tree); err != nil {
		return err
	}
	if err := unzipData(filepath.Join(cache, dataZip), tree); err != nil {
		return err
	}
	tz, err := os.ReadDir(filepath.Join(cache, tzDir))
	if err != nil {
		return err
	}
	for _, e := range tz {
		b, err := os.ReadFile(filepath.Join(cache, tzDir, e.Name()))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(tree, "data", "misc", e.Name()), b, 0o644); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(tree, "filter.json"), filter, 0o644); err != nil {
		return err
	}

	// Every generator over the tree, each pool made afresh rather than
	// seeded with the package's, whose names the filter leaves out.
	work := filepath.Join(slim, "work")
	cmd := exec.Command("go", "run", "./internal/profilegen", "-seed=false", "-tree", tree,
		"-sources", filepath.Join(cache, sourcesTgz), "-export", filepath.Join(cache, exportZip),
		"-dat", filepath.Join(cache, sourcesTgz), "-ucd", filepath.Join(cache, ucdDir),
		"-work", work)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("profilegen: %w", err)
	}
	// What generators that do not read ICU's data sources write, which no
	// filter changes, is the package's own.
	made := filepath.Join(work, "data")
	for _, name := range unfiltered {
		b, err := os.ReadFile(filepath.Join("data", name))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(made, name), b, 0o644); err != nil {
			return err
		}
	}
	pack, err := datapack.Build(os.DirFS(made))
	if err != nil {
		return err
	}
	z, err := zpack.Encode(pack)
	if err != nil {
		return err
	}
	if err := writeset.WriteFile("data.slim.pack.zst", z); err != nil {
		return err
	}
	fmt.Printf("slimgen: %d bytes, %d compressed\n", len(pack), len(z))
	return nil
}

// unzipData writes the archive's data/ into dir/data.
func unzipData(archive, dir string) error {
	z, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer z.Close()
	for _, f := range z.File {
		name := path.Clean(f.Name)
		if !strings.HasPrefix(name, "data/") || f.FileInfo().IsDir() {
			continue
		}
		if strings.Contains(name, "..") {
			return fmt.Errorf("%s: an entry outside the archive's tree", f.Name)
		}
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return err
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			return err
		}
	}
	return nil
}
