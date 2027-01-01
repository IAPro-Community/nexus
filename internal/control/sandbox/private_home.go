package sandbox

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// Covering a file in place is not enough: the cover belongs to the file that
// was there, and a program of the machine that renews a credential replaces the
// file. The folders that hold credentials are therefore assembled on an empty
// folder with everything that may be seen, so what is left out does not exist
// inside, whatever happens outside.
//
// The home itself is the exception. Each entry is one more mount and the time of
// a launch grows with the square of them, so the files directly in it are covered
// in place, and one replaced during a mission becomes readable again.

// maxAssembledEntries keeps the launch fast.
const maxAssembledEntries = 400

// assembleFolders returns the mounts of the folders that hold the files, and the
// files that have to be covered in place, because their folder is too large or
// is the home. A missing file counts: signing in may create it.
func assembleFolders(home string, files, hidden []string, empty string) (args, inPlace, folders []string) {
	secrets := map[string][]string{}
	if resolved, err := filepath.EvalSymlinks(home); err == nil {
		home = resolved
	}
	for _, path := range files {
		folder, err := filepath.EvalSymlinks(filepath.Dir(path))
		if err != nil || insideAny(folder, hidden) {
			continue
		}
		path = filepath.Join(folder, filepath.Base(path))
		if target, err := filepath.EvalSymlinks(path); err == nil && target != path {
			inPlace = append(inPlace, target)
			continue
		}
		if folder == home {
			inPlace = append(inPlace, path)
			continue
		}
		if secrets[folder] == nil {
			folders = append(folders, folder)
		}
		secrets[folder] = append(secrets[folder], filepath.Base(path))
	}
	// A folder comes before the ones inside it, which are mounted over it.
	sort.Strings(folders)
	entries := 0
	assembled := folders[:0]
	for _, folder := range folders {
		mounts, count, ok := assembleFolder(folder, secrets[folder], empty)
		if !ok || entries+count > maxAssembledEntries {
			for _, name := range secrets[folder] {
				inPlace = append(inPlace, filepath.Join(folder, name))
			}
			continue
		}
		entries += count
		args = append(args, mounts...)
		assembled = append(assembled, folder)
	}
	return args, inPlace, assembled
}

func assembleFolder(folder string, secrets []string, empty string) (args []string, count int, ok bool) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, 0, false
	}
	args = []string{"--tmpfs", folder}
	for _, entry := range entries {
		path := filepath.Join(folder, entry.Name())
		switch {
		case slices.Contains(secrets, entry.Name()):
			args = append(args, "--ro-bind", empty, path)
		case copyOfSecret(entry.Name(), secrets):
		case entry.Type()&os.ModeSocket != 0:
		case entry.Type()&os.ModeSymlink != 0:
			if target, err := os.Readlink(path); err == nil {
				args = append(args, "--symlink", target, path)
			}
		default:
			args = append(args, "--ro-bind-try", path, path)
		}
	}
	return args, len(entries), true
}

// copyOfSecret finds the copies that programs keep beside a credential, such as
// config.toml.bak and auth.json.tmp.
func copyOfSecret(name string, secrets []string) bool {
	return slices.ContainsFunc(secrets, func(secret string) bool { return strings.HasPrefix(name, secret) })
}

// installRoot is the folder that a program in a hidden folder needs to run: its
// package tree or the version that holds its bin folder. It is the program
// itself when that folder is the hidden one.
func installRoot(executable string, hidden []string) string {
	root := executable
	if before, _, ok := strings.Cut(executable, "/node_modules/"); ok {
		root = before + "/node_modules"
	} else if dir := filepath.Dir(executable); filepath.Base(dir) == "bin" {
		root = filepath.Dir(dir)
	}
	for _, dir := range hidden {
		if insideAny(dir, []string{root}) {
			return executable
		}
	}
	return root
}
