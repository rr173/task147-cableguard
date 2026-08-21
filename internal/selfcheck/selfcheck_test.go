package selfcheck

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	out, e := Run(filepath.Join(t.TempDir(), "smoke.db"))
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(out, "stations=3") {
		t.Fatalf("unexpected output %q", out)
	}
}
