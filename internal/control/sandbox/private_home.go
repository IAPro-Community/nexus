package sandbox

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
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

// folderPlan is what must not appear in a folder.
type folderPlan struct {
	secrets []string
	// omitted are the entries left out because of the sockets they hold.
	omitted []string
	sockets []string
}

// folderAssembly is the result of planning all the folders together.
type folderAssembly struct {
	args []string
	// folders are the ones assembled.
	folders []string
	// files and lateSockets have to be covered in place, after args: their
	// folder is the home, is too large or contains what the launch opens.
	files       []string
	lateSockets []string
	// firstSockets are covered in place before every other mount.
	firstSockets []string
}

// assembleFolders plans the folders that hold the files and those of the sockets
// that cannot be covered in place. bwrap refuses to start when a socket
// disappears before it is covered, and the ones that come and go are new; and a
// cover made before the folder around it is assembled would be undone. A missing
// file counts: signing in may create it.
func assembleFolders(home string, files, sockets, hidden, opened []string, empty string) folderAssembly {
	var result folderAssembly
	plans := map[string]*folderPlan{}
	plan := func(folder string) *folderPlan {
		if plans[folder] == nil {
			plans[folder] = &folderPlan{}
		}
		return plans[folder]
	}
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
			result.files = append(result.files, target)
			continue
		}
		if folder == home {
			result.files = append(result.files, withCopies(folder, filepath.Base(path))...)
			continue
		}
		plan(folder).secrets = append(plan(folder).secrets, filepath.Base(path))
	}
	// The folders with credentials come first, so that they fit in the limit.
	order := slices.Sorted(maps.Keys(plans))
	withSecrets := slices.Clone(order)
	var lasting []string
	assembleAround := func(path string) {
		folder, name := filepath.Dir(path), filepath.Base(path)
		for !slices.Contains(withSecrets, folder) && newFolder(folder) {
			folder, name = filepath.Dir(folder), filepath.Base(folder)
		}
		if insideAny(home, []string{folder}) || slices.ContainsFunc(opened, func(dir string) bool { return insideAny(dir, []string{folder}) }) {
			result.lateSockets = append(result.lateSockets, path)
			return
		}
		if plans[folder] == nil {
			order = append(order, folder)
		}
		plan(folder).omitted = append(plan(folder).omitted, name)
		plan(folder).sockets = append(plan(folder).sockets, path)
	}
	for _, path := range sockets {
		if newSocket(path) {
			assembleAround(path)
		} else {
			lasting = append(lasting, path)
		}
	}
	// Assembling a folder brings back what is deeper in it, so its old sockets
	// are covered after it.
	for _, path := range lasting {
		if insideAny(filepath.Dir(path), order) {
			result.lateSockets = append(result.lateSockets, path)
		} else {
			result.firstSockets = append(result.firstSockets, path)
		}
	}
	entries := 0
	mounts := map[string][]string{}
	for _, folder := range order {
		args, count, ok := assembleFolder(folder, plans[folder], empty)
		if !ok || entries+count > maxAssembledEntries {
			for _, name := range plans[folder].secrets {
				result.files = append(result.files, withCopies(folder, name)...)
			}
			result.lateSockets = append(result.lateSockets, plans[folder].sockets...)
			continue
		}
		entries += count
		mounts[folder] = args
	}
	// A folder comes before the ones inside it, which are mounted over it.
	result.folders = slices.Sorted(maps.Keys(mounts))
	for _, folder := range result.folders {
		result.args = append(result.args, mounts[folder]...)
	}
	return result
}

func assembleFolder(folder string, plan *folderPlan, empty string) (args []string, count int, ok bool) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, 0, false
	}
	args = []string{"--tmpfs", folder}
	for _, entry := range entries {
		path := filepath.Join(folder, entry.Name())
		switch {
		case slices.Contains(plan.secrets, entry.Name()):
			args = append(args, "--ro-bind", empty, path)
		case copyOfSecret(entry.Name(), plan.secrets):
		case slices.Contains(plan.omitted, entry.Name()):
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

// withCopies returns the credential and the copies of it that exist beside it. One
// that has just been written is the temporary file of a program: it may be gone
// before it is covered, and bwrap would refuse to start.
func withCopies(folder, secret string) []string {
	files := []string{filepath.Join(folder, secret)}
	entries, _ := os.ReadDir(folder)
	for _, entry := range entries {
		path := filepath.Join(folder, entry.Name())
		if entry.Name() == secret || !copyOfSecret(entry.Name(), []string{secret}) {
			continue
		}
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && time.Since(info.ModTime()) >= newFileAge {
			files = append(files, path)
		}
	}
	return files
}

// installRoot is the folder that a program in a hidden folder needs to run: its
// package tree or the version that holds its bin folder. It is the program
// itself when that folder is the hidden one or a home, such as the one of another
// account, which holds much more than the program.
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
	// ~/.local and the like hold many programs; a Python environment, only one.
	_, err := os.Stat(filepath.Join(root, "pyvenv.cfg"))
	if (strings.HasPrefix(filepath.Base(root), ".") && err != nil) || looksLikeHome(root) {
		return executable
	}
	return root
}

// looksLikeHome only counts folders: a package may have a file such as .npmrc.
func looksLikeHome(folder string) bool {
	return slices.ContainsFunc(slices.Concat(privateHomeDirs, privateHomeFiles), func(entry string) bool {
		first, _, _ := strings.Cut(entry, "/")
		info, err := os.Stat(filepath.Join(folder, first))
		return err == nil && info.IsDir()
	})
}
