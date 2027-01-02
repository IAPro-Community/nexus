package launcher

import (
	"path/filepath"
	"testing"
)

func TestHostLogPathStaysInTheLogFolder(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	folder := filepath.Dir(HostLogPath("rt_ok"))
	for _, id := range []string{"", "../../secret", "/etc/x"} {
		if got := HostLogPath(id); filepath.Dir(got) != folder {
			t.Errorf("HostLogPath(%q) = %q", id, got)
		}
	}
}
