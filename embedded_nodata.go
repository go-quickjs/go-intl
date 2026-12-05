//go:build gointl_nodata

package intl

// emptyPack is a valid zero-file IPAK v1 pack so Embedded reports
// ErrNotFound for every marker without embedding any tables.
const emptyPack = "IPAK\x01\x00\x00\x00\x00"

func embeddedData() string { return emptyPack }
