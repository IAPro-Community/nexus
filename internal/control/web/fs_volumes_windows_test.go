//go:build windows

package web

import "testing"

func TestDriveBookmarkLabelFollowsExplorer(t *testing.T) {
	if got := driveBookmarkLabel("C", "SSD 1TB"); got != "SSD 1TB (C:)" {
		t.Fatalf("labelled drive = %q", got)
	}
	if got := driveBookmarkLabel("D", ""); got != `D:\` {
		t.Fatalf("unlabelled drive = %q", got)
	}
}
