package crew

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata/srgs-en.grxml from SRGS")

// SRGS is the v0.29.0 document byte for byte: merging with an application's
// commands (SRGSWith) does not change it.
func TestSRGSUnchanged(t *testing.T) {
	g, err := SRGS()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join("testdata", "srgs-en.grxml")
	if *update {
		if err := os.WriteFile(path, []byte(g), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if g != string(want) {
		t.Errorf("SRGS changed:\n%s", g)
	}
}
