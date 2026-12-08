package temporal

import (
	"testing"

	"github.com/go-quickjs/go-intl/chrome"

	"github.com/go-quickjs/go-intl/internal/buildtag"
)

// TestChromeZoneUpdates replays the lines of testdata/temporal_node.js
// that Chrome 159, whose zones are tz 2026f's, answers otherwise than
// 158.0.8127.107, whose zones are 2026e's, each over its own Chrome's data:
// Brazil's clocks went back in 1966 at midnight on 1 March, not at 23:00
// the day before. Temporal's recordings are otherwise Node's to replay.
func TestChromeZoneUpdates(t *testing.T) {
	buildtag.NeedsFull(t, "full data, which a Chrome profile is an overlay of")
	const file = "temporal_node.txt.gz"
	versions := []string{"158.0.8127.107", "159.0.8154.33"}
	older, newer := recordedLines(t, versions[0], file), recordedLines(t, versions[1], file)
	if len(older) != len(newer) {
		t.Fatalf("%d lines and %d", len(older), len(newer))
	}
	var differ []int
	for i := range older {
		if older[i] != newer[i] && older[i] != "" && older[i][0] != '#' {
			differ = append(differ, i)
		}
	}
	if len(differ) != 15 {
		t.Fatalf("%d lines differ, want 15", len(differ))
	}
	for k, lines := range [][]string{older, newer} {
		p, err := chrome.ForVersion(versions[k])
		if err != nil {
			t.Fatal(err)
		}
		h, err := newHarnessFrom(p.Source)
		if err != nil {
			t.Fatal(err)
		}
		h.compat = p.Compat
		for _, i := range differ {
			if _, wrong := h.replay(t, []byte(lines[i])); wrong != "" {
				t.Errorf("Chrome %s: %s", versions[k], wrong)
			}
		}
	}
}
