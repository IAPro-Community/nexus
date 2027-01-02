// Package storage reclaims disk space that account profiles duplicate. It only
// removes tool caches from a fixed list, and hard-links identical provider
// binaries. Conversations, logins and settings are never candidates.
package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// cacheDirs are the profile-relative directories a tool recreates on demand.
var cacheDirs = []string{
	".cache/yarn",
	".cache/npm",
	".cache/go-build",
	".cache/go-tmp",
	".cache/ms-playwright",
	".cache/ms-playwright-go",
	".cache/Cypress",
	".cache/electron",
	".cache/electron-builder",
	".local/share/yarn/berry",
	".npm/_cacache",
	"go/pkg/mod",
}

// versionsDir holds one large binary per installed provider version.
const versionsDir = ".local/share/claude/versions"

// Item is one cache directory to remove.
type Item struct {
	Profile string `json:"profile"`
	Path    string `json:"path"`
	Bytes   int64  `json:"bytes"`
}

// Link replaces Path with a hard link to the identical file Target.
type Link struct {
	Path   string `json:"path"`
	Target string `json:"target"`
	Bytes  int64  `json:"bytes"`
}

// Report describes what cleaning would do.
type Report struct {
	Items            []Item   `json:"items"`
	Links            []Link   `json:"links"`
	Skipped          []string `json:"skipped_in_use"`
	ReclaimableBytes int64    `json:"reclaimable_bytes"`
}

// Plan inspects <root>/<provider>/<profile>/home without changing anything.
// Profiles for which inUse reports true keep their caches.
func Plan(root string, inUse func(home string) bool) (Report, error) {
	homes, err := filepath.Glob(filepath.Join(root, "*", "*", "home"))
	if err != nil {
		return Report{}, err
	}
	sort.Strings(homes)
	var report Report
	versions := map[string][]string{}
	for _, home := range homes {
		rel, err := filepath.Rel(root, filepath.Dir(home))
		if err != nil {
			return Report{}, err
		}
		if entries, err := os.ReadDir(filepath.Join(home, versionsDir)); err == nil && plainPath(home, versionsDir) {
			for _, entry := range entries {
				if entry.Type().IsRegular() {
					versions[entry.Name()] = append(versions[entry.Name()], filepath.Join(home, versionsDir, entry.Name()))
				}
			}
		}
		if inUse(home) {
			report.Skipped = append(report.Skipped, filepath.ToSlash(rel))
			continue
		}
		for _, dir := range cacheDirs {
			if !plainPath(home, dir) {
				continue
			}
			path := filepath.Join(home, filepath.FromSlash(dir))
			size := Size(path)
			report.Items = append(report.Items, Item{Profile: filepath.ToSlash(rel), Path: path, Bytes: size})
			report.ReclaimableBytes += size
		}
	}
	names := make([]string, 0, len(versions))
	for name := range versions {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		for _, link := range duplicates(versions[name]) {
			report.Links = append(report.Links, link)
			report.ReclaimableBytes += link.Bytes
		}
	}
	return report, nil
}

// Apply carries out a plan produced by Plan.
func Apply(report Report) error {
	for _, item := range report.Items {
		// Go module files are read-only; their directories block removal.
		_ = filepath.WalkDir(item.Path, func(path string, entry fs.DirEntry, err error) error {
			if err == nil && entry.IsDir() {
				_ = os.Chmod(path, 0o700)
			}
			return nil
		})
		if err := os.RemoveAll(item.Path); err != nil {
			return fmt.Errorf("remove %s: %w", item.Path, err)
		}
	}
	for _, link := range report.Links {
		temp := link.Path + ".nexus-link"
		_ = os.Remove(temp)
		if err := os.Link(link.Target, temp); err != nil {
			return fmt.Errorf("link %s: %w", link.Path, err)
		}
		if err := os.Rename(temp, link.Path); err != nil {
			_ = os.Remove(temp)
			return fmt.Errorf("replace %s: %w", link.Path, err)
		}
	}
	return nil
}

// Size sums the regular files under path without following symlinks.
func Size(path string) int64 {
	var total int64
	_ = filepath.WalkDir(path, func(_ string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return nil
		}
		if info, err := entry.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

// plainPath reports that every component of dir under home is a real directory.
// A symlink anywhere means the data belongs somewhere else.
func plainPath(home, dir string) bool {
	path := home
	for _, part := range strings.Split(dir, "/") {
		path = filepath.Join(path, part)
		info, err := os.Lstat(path)
		if err != nil || !info.IsDir() {
			return false
		}
	}
	return true
}

// duplicates pairs each file with an earlier one holding the same bytes.
func duplicates(paths []string) []Link {
	kept := map[string]string{}
	var links []Link
	for _, path := range paths {
		info, err := os.Lstat(path)
		if err != nil {
			continue
		}
		sum, err := digest(path)
		if err != nil {
			continue
		}
		key := fmt.Sprintf("%d:%s:%s", info.Size(), info.Mode(), sum)
		target, seen := kept[key]
		if !seen {
			kept[key] = path
			continue
		}
		if other, err := os.Lstat(target); err == nil && !os.SameFile(info, other) {
			links = append(links, Link{Path: path, Target: target, Bytes: info.Size()})
		}
	}
	return links
}

func digest(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
