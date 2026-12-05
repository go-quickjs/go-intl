package datapack

import "strings"

// SlimKeep reports whether a path under data/ belongs in the slim embedded
// pack (data_slim.pack.gz, built with -tags gointl_slim).
//
// It omits the four largest optional data sets:
//   - zone display names (zonenamesshared.bin, zonenames/*): zones degrade to
//     GMT offset strings
//   - display names (namesshared.bin, names/*): Intl.DisplayNames is omitted
//   - dictionary break tables (brkitr/*dict.bin): Segmenter keeps UAX #29
//     rules and skips dictionary-based splitting
//   - per-locale collation tailorings (collation/* except collation/und.bin):
//     Collator falls back to the root Unicode Collation Algorithm
//
// Every locale's numbers, dates, calendars, time zones, plurals, lists,
// relative times, units, durations, normalization and Temporal data stay.
func SlimKeep(path string) bool {
	switch path {
	case "zonenamesshared.bin", "namesshared.bin":
		return false
	}
	if strings.HasPrefix(path, "zonenames/") || strings.HasPrefix(path, "names/") {
		return false
	}
	if strings.HasPrefix(path, "brkitr/") && strings.HasSuffix(path, "dict.bin") {
		return false
	}
	if strings.HasPrefix(path, "collation/") && path != "collation/und.bin" {
		return false
	}
	return true
}
