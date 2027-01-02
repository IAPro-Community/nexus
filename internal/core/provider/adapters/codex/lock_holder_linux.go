//go:build linux

package codex

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

// LockedInodes maps each process to the inodes it holds an exclusive flock on.
func LockedInodes(procRoot string) map[int]map[uint64]bool {
	return flockedInodes(procRoot, "WRITE")
}

func flockedInodes(procRoot, mode string) map[int]map[uint64]bool {
	held := map[int]map[uint64]bool{}
	f, err := os.Open(filepath.Join(procRoot, "locks"))
	if err != nil {
		return held
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 6 || fields[1] != "FLOCK" || fields[3] != mode {
			continue
		}
		pid, err := strconv.Atoi(fields[4])
		if err != nil {
			continue
		}
		parts := strings.Split(fields[5], ":")
		inode, err := strconv.ParseUint(parts[len(parts)-1], 10, 64)
		if err != nil {
			continue
		}
		if held[pid] == nil {
			held[pid] = map[uint64]bool{}
		}
		held[pid][inode] = true
	}
	return held
}

func inodeOf(path string) uint64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0
	}
	return stat.Ino
}

// lockHolders finds who holds each conversation lock in dir.
func lockHolders(dir string) map[string]lockHolder {
	holders := map[string]lockHolder{}
	locks, _ := filepath.Glob(filepath.Join(dir, "*.lock"))
	if len(locks) == 0 {
		return holders
	}
	byInode := map[uint64]int{}
	for pid, inodes := range LockedInodes("/proc") {
		for inode := range inodes {
			byInode[inode] = pid
		}
	}
	leases := leaseHomes()
	for _, lock := range locks {
		id := strings.TrimSuffix(filepath.Base(lock), ".lock")
		if pid := byInode[inodeOf(lock)]; pid != 0 && IsSessionID(id) {
			holders[id] = lockHolder{pid: pid, home: processCodexHome(pid, leases)}
		}
	}
	return holders
}

// leaseHomes maps each Nexus process to the account home it keeps a TUI lease on.
func leaseHomes() map[int][]string {
	leases := map[int][]string{}
	homes, err := codexHomes()
	if err != nil {
		return leases
	}
	shared := flockedInodes("/proc", "READ")
	for _, home := range homes {
		inode := inodeOf(tuiLockPath(home.path))
		if home.profile == "" || inode == 0 {
			continue
		}
		for pid, inodes := range shared {
			if inodes[inode] {
				leases[pid] = append(leases[pid], home.path)
			}
		}
	}
	return leases
}

// processCodexHome is the Codex home a process uses, or "" when unknown. Codex
// hides its own environment, so the account comes from the Nexus process above
// it, which holds the account's lease for as long as Codex runs.
func processCodexHome(pid int, leases map[int][]string) string {
	for at, depth := pid, 0; at > 1 && depth < 8; at, depth = parentPID(at), depth+1 {
		if homes := leases[at]; len(homes) == 1 {
			return homes[0]
		} else if len(homes) > 1 {
			return ""
		}
	}
	raw, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "environ"))
	if err != nil {
		return ""
	}
	home := ""
	for _, entry := range strings.Split(string(raw), "\x00") {
		if value, ok := strings.CutPrefix(entry, "CODEX_HOME="); ok && value != "" {
			return filepath.Clean(value)
		}
		if value, ok := strings.CutPrefix(entry, "HOME="); ok && value != "" {
			home = filepath.Join(value, ".codex")
		}
	}
	return home
}

func parentPID(pid int) int {
	parent, _ := strconv.Atoi(processStatus(pid, "PPid:"))
	return parent
}

func processStatus(pid int, field string) string {
	raw, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "status"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if fields := strings.Fields(line); len(fields) > 1 && fields[0] == field {
			return fields[1]
		}
	}
	return ""
}

// runningCodexHomes lists where this user's Codex processes run. One whose home
// is unknown is still listed, by its process number.
var runningCodexHomes = func() []string {
	leases := leaseHomes()
	homes := map[string]bool{}
	entries, _ := os.ReadDir("/proc")
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		name, err := os.ReadFile(filepath.Join("/proc", entry.Name(), "comm"))
		if err != nil || strings.TrimSpace(string(name)) != "codex" || processStatus(pid, "Uid:") != strconv.Itoa(os.Getuid()) {
			continue
		}
		home := processCodexHome(pid, leases)
		if home == "" {
			home = "PID " + entry.Name()
		}
		homes[home] = true
	}
	list := make([]string, 0, len(homes))
	for home := range homes {
		list = append(list, home)
	}
	sort.Strings(list)
	return list
}
