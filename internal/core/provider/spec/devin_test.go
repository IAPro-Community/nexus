package spec

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDevinCanonicalAliases(t *testing.T) {
	for _, tc := range []struct {
		in   []string
		want []string
	}{
		{[]string{"--yolo"}, []string{"--permission-mode", "dangerous"}},
		{[]string{"-y"}, []string{"--permission-mode", "dangerous"}},
		{[]string{"--continue"}, []string{"--continue"}},
		{[]string{"--resume", "abc123"}, []string{"--resume", "abc123"}},
		{[]string{"--print"}, []string{"--print"}},
		{[]string{"--accept-edits"}, []string{"--permission-mode", "accept-edits"}},
	} {
		if got := Normalize("devin", tc.in, nil); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("Normalize(devin, %q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestDevinProfileIsolatesWindowsProfileFolders(t *testing.T) {
	home := filepath.Join("profiles", "devin", "work", "home")
	env := MustGet("devin").EnvKeys(home, "bin", "work")
	// Devin derives credentials.toml from USERPROFILE\AppData\Roaming, so all
	// three must point inside the profile or accounts leak between profiles.
	for _, key := range []string{"USERPROFILE", "APPDATA", "LOCALAPPDATA"} {
		if !strings.HasPrefix(env[key], home) {
			t.Errorf("%s = %q, want a path under the profile home %q", key, env[key], home)
		}
	}
	for _, dir := range DevinProfileDirs(home) {
		if !strings.HasPrefix(dir, home) {
			t.Errorf("profile dir %q escapes the profile home", dir)
		}
	}
}

func TestDevinStaysOutOfSharedDaemon(t *testing.T) {
	if !reflect.DeepEqual(DevinInProcessArgs, []string{"--process-model", "in-process"}) {
		t.Fatalf("DevinInProcessArgs = %q", DevinInProcessArgs)
	}
	if got := WithDevinInProcess([]string{"--model", "swe-2-1"}); !reflect.DeepEqual(got, []string{"--process-model", "in-process", "--model", "swe-2-1"}) {
		t.Fatalf("WithDevinInProcess = %q", got)
	}
}

// Supervised launches build the command in the launcher and again in the
// detached host from the stored args. A repeated --process-model made Devin
// exit with status 2 before the session started.
func TestDevinProcessModelIsNotDuplicatedWhenBuiltTwice(t *testing.T) {
	once := WithDevinInProcess([]string{"--model", "swe-2-1"})
	twice := WithDevinInProcess(once)
	if !reflect.DeepEqual(once, twice) {
		t.Fatalf("second build changed args: %q -> %q", once, twice)
	}
	user := WithDevinInProcess([]string{"--process-model=daemon"})
	if !reflect.DeepEqual(user, []string{"--process-model=daemon"}) {
		t.Fatalf("explicit user process model was overridden: %q", user)
	}
}
