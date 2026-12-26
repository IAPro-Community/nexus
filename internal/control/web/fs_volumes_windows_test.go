//go:build windows

package web

import "testing"

func TestDriveBookmarkLabelFollowsExplorer(t *testing.T) {
	if got := driveBookmarkLabel("C", "SSD 1TB"); got != "SSD 1TB (C:)" {
		t.Fatalf("labeled drive = %q", got)
	}
	if got := driveBookmarkLabel("D", ""); got != `D:\` {
		t.Fatalf("unlabeled drive = %q", got)
	}
}
