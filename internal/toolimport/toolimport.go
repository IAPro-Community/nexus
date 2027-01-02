// Package toolimport reads the folders a person uses in other tools. It opens
// their files for reading only and asks for nothing else they keep.
package toolimport

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

// Tool is a program whose folders can be brought to Nexus.
type Tool string

const (
	Herdr Tool = "herdr"
	Orca  Tool = "orca"
)

// Status tells whether the folders of a tool could be read.
type Status string

const (
	Ready Status = "ready"
	// Unsupported means the files are not in a format known here.
	Unsupported Status = "unsupported"
	// OpenOnce means the last changes wait for the tool itself to save them.
	OpenOnce Status = "open_once"
)

const (
	maxDocument = 8 << 20
	maxFolders  = 500
	maxName     = 200
	maxPath     = 4096
	readTimeout = 3 * time.Second
)

// Folder is a place the person works in. Nothing about it was checked yet.
type Folder struct {
	Name string
	Path string
	// Remote folders live in another machine.
	Remote bool
}

// Source is one tool with data on this computer. Without Ready it has no
// folders: a tool is never read by halves.
type Source struct {
	Tool    Tool
	Status  Status
	Folders []Folder
}

var (
	errFormat   = errors.New("unknown format")
	errOpenOnce = errors.New("changes not saved yet")
)

// Read returns the tools that have data under home.
func Read(ctx context.Context, home string) []Source {
	sources := []Source{}
	for _, tool := range []struct {
		id   Tool
		base string
		file string
		read func(context.Context, string) ([]Folder, error)
	}{
		{Herdr, filepath.Join(home, ".local", "state", "herdr-core"), filepath.Join("*", "docs.json"), readHerdr},
		{Orca, filepath.Join(home, ".config"), filepath.Join("orca*", "profiles", "*", "profile-state.db"), readOrca},
	} {
		files, _ := filepath.Glob(filepath.Join(tool.base, tool.file))
		if len(files) == 0 {
			continue
		}
		sources = append(sources, readTool(ctx, tool.id, tool.base, files, tool.read))
	}
	return sources
}

func readTool(ctx context.Context, id Tool, base string, files []string, read func(context.Context, string) ([]Folder, error)) Source {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	var all []Folder
	for _, file := range files {
		if !inside(base, file) {
			return Source{Tool: id, Status: Unsupported}
		}
		folders, err := read(ctx, file)
		switch {
		case errors.Is(err, errOpenOnce):
			return Source{Tool: id, Status: OpenOnce}
		case err != nil:
			return Source{Tool: id, Status: Unsupported}
		}
		all = append(all, folders...)
	}
	return Source{Tool: id, Status: Ready, Folders: usable(all)}
}

// inside rejects a file that is a link to somewhere else.
func inside(base, file string) bool {
	realBase, err := filepath.EvalSymlinks(base)
	if err != nil {
		return false
	}
	realFile, err := filepath.EvalSymlinks(file)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(realBase, realFile)
	return err == nil && filepath.IsLocal(rel)
}

// usable drops repeated and impossible paths and limits what reaches a screen.
func usable(folders []Folder) []Folder {
	type place struct {
		path   string
		remote bool
	}
	seen := map[place]bool{}
	out := []Folder{}
	for _, f := range folders {
		if len(f.Path) > maxPath || strings.ContainsFunc(f.Path, unicode.IsControl) || !filepath.IsAbs(f.Path) {
			continue
		}
		f.Path = filepath.Clean(f.Path)
		at := place{f.Path, f.Remote}
		if seen[at] {
			continue
		}
		seen[at] = true
		if f.Name = PlainName(f.Name); f.Name == "" {
			f.Name = filepath.Base(f.Path)
		}
		out = append(out, f)
		if len(out) == maxFolders {
			break
		}
	}
	return out
}

// PlainName makes a name from outside safe to show in one line.
func PlainName(name string) string {
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, name)
	if letters := []rune(name); len(letters) > maxName {
		name = string(letters[:maxName])
	}
	return strings.TrimSpace(name)
}

func fileSize(file string) int64 {
	info, err := os.Stat(file)
	if err != nil {
		return -1
	}
	return info.Size()
}
