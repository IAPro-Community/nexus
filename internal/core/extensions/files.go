package extensions

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var slug = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}$`)
var digestRE = regexp.MustCompile(`^[0-9a-f]{64}$`)

func hash(v any) string {
	b, _ := json.Marshal(v)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

func ordinaryDir(path string) bool {
	fi, err := os.Lstat(path)
	return err == nil && fi.IsDir() && fi.Mode()&os.ModeSymlink == 0
}

// Do not follow a redirected ancestor (including a junction) when materializing
// an extension. Never use the host-linking copy helpers on package data.
func privateDir(base, rel string, create bool) (string, error) {
	if !ordinaryDir(base) || !filepath.IsLocal(rel) {
		return "", ErrInvalid
	}
	dir := base
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		dir = filepath.Join(dir, part)
		if create {
			if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
				return "", err
			}
		}
		if !ordinaryDir(dir) {
			return "", ErrInvalid
		}
	}
	return dir, nil
}

func safeName(s string) bool {
	return slug.MatchString(s) && !strings.HasSuffix(s, ".") && filepath.IsLocal(s) && !strings.EqualFold(s, "synced")
}

func sensitive(name string) bool {
	n := strings.ToLower(name)
	switch n {
	case "auth.json", "auth.toml", "credentials", "credentials.json", "secrets.json", "tokens.json", "token.json", "config.toml", "settings.json", ".npmrc", ".netrc", "id_rsa", "id_ed25519", "session.json", "cookies", "cookies.json", ".claude.json", ".credentials.json", "credentials.yaml", "credentials.yml", "node_modules", ".git", ".ssh", ".codex", ".claude", ".claude-plugin", ".codex-plugin", ".mcp.json":
		return true
	}
	return strings.HasPrefix(n, ".env") || strings.HasSuffix(n, ".pem") || strings.HasSuffix(n, ".key") || strings.HasSuffix(n, ".p12")
}

// packageTree hashes relative names, executable bits and every byte, independently
// of the provider home. A partial copy is never accepted as a valid snapshot.
func packageTree(src, dst string) (string, error) {
	if !ordinaryDir(src) {
		return "", ErrInvalid
	}
	r, err := os.OpenRoot(src)
	if err != nil {
		return "", err
	}
	defer r.Close()
	h := sha256.New()
	var total int64
	count := 0
	found := false
	err = fs.WalkDir(r.FS(), ".", func(rel string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		count++
		if count > 2048 || strings.Count(rel, "/") > 16 || d.Type()&fs.ModeSymlink != 0 || sensitive(d.Name()) {
			return ErrInvalid
		}
		local, err := filepath.Localize(rel)
		if err != nil {
			return err
		}
		info, err := r.Lstat(local)
		if err != nil {
			return err
		}
		if info.IsDir() {
			if dst != "" {
				return os.Mkdir(filepath.Join(dst, local), 0700)
			}
			return nil
		}
		if !info.Mode().IsRegular() || info.Size() > 8<<20 || total+info.Size() > 32<<20 {
			return ErrInvalid
		}
		total += info.Size()
		if rel == "SKILL.md" {
			if info.Size() == 0 || info.Size() > 256<<10 {
				return ErrInvalid
			}
			found = true
		}
		perm := os.FileMode(0600)
		if info.Mode()&0111 != 0 {
			perm = 0700
		}
		fmt.Fprintf(h, "%d:%s:%d:%d:", len(rel), rel, perm, info.Size())
		f, err := r.Open(local)
		if err != nil {
			return err
		}
		defer f.Close()
		current, err := f.Stat()
		if err != nil || !os.SameFile(info, current) {
			return ErrStale
		}
		var out io.Writer = h
		var to *os.File
		if dst != "" {
			to, err = os.OpenFile(filepath.Join(dst, local), os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm)
			if err != nil {
				return err
			}
			out = io.MultiWriter(h, to)
		}
		n, copyErr := io.Copy(out, io.LimitReader(f, info.Size()+1))
		if to != nil {
			if e := to.Close(); e != nil {
				return e
			}
		}
		if copyErr != nil || n != info.Size() {
			return ErrStale
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if !found {
		return "", ErrInvalid
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func readFile(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > 8<<20 {
		return nil, ErrInvalid
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, 8<<20))
}

func writeJSON(path string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if len(b) > 8<<20 {
		return ErrInvalid
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".state-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(b); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func copyChecked(src, dir, name, digest string) error {
	tmp, err := os.MkdirTemp(dir, ".install-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	got, err := packageTree(src, tmp)
	if err != nil || got != digest {
		return ErrStale
	}
	return os.Rename(tmp, filepath.Join(dir, name))
}

func (l *library) snapshot(src, digest string) error {
	if !digestRE.MatchString(digest) {
		return ErrInvalid
	}
	dir, err := privateDir(l.dir, "packages", true)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, digest)
	if _, err = os.Lstat(path); !os.IsNotExist(err) {
		actual, err := packageTree(path, "")
		if err != nil || actual != digest {
			return ErrStale
		}
		return nil
	}
	return copyChecked(src, dir, digest, digest)
}
