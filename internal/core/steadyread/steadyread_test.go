package steadyread

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRetryWaitsOnlyForAFileInUse(t *testing.T) {
	busy, broken := errors.New("in use"), errors.New("broken")
	isBusy := func(err error) bool { return errors.Is(err, busy) }
	for _, test := range []struct {
		name    string
		fails   []error
		reads   int
		wantErr error
	}{
		{"free", nil, 1, nil},
		{"released on the third read", []error{busy, busy}, 3, nil},
		{"other failure is final", []error{broken}, 1, broken},
		{"never released", []error{busy, busy, busy, busy, busy, busy}, 5, busy},
	} {
		t.Run(test.name, func(t *testing.T) {
			reads, waited := 0, time.Duration(0)
			data, err := retry(func() ([]byte, error) {
				reads++
				if reads <= len(test.fails) {
					return nil, test.fails[reads-1]
				}
				return []byte("ok"), nil
			}, isBusy, func(d time.Duration) { waited += d })
			if !errors.Is(err, test.wantErr) || reads != test.reads || waited > 75*time.Millisecond {
				t.Fatalf("err=%v reads=%d waited=%s", err, reads, waited)
			}
			if test.wantErr == nil && string(data) != "ok" {
				t.Fatalf("data=%q", data)
			}
		})
	}
}

func TestFileReportsAMissingFile(t *testing.T) {
	if _, err := File(filepath.Join(t.TempDir(), "none")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("err=%v", err)
	}
}
