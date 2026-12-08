package chrome_test

import (
	"testing"

	"github.com/go-quickjs/go-intl/chrome"
	"github.com/go-quickjs/go-intl/internal/buildtag"
)

// A profile is an overlay of the full data, and a build that embeds less
// of it, or none, has no profile to give.
func TestForVersionNeedsTheFullData(t *testing.T) {
	_, err := chrome.ForVersion("159")
	if (err == nil) != buildtag.Full {
		t.Errorf("ForVersion(159): %v, in a build with the full data: %v", err, buildtag.Full)
	}
}
