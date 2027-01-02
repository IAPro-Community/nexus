//go:build !windows

package web

// volumeBookmarks is Windows-only: Unix hosts expose a single root ("/").
func volumeBookmarks() []FSBookmark { return nil }
