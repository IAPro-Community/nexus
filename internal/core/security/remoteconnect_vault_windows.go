package security

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"unsafe"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
	"golang.org/x/sys/windows"
)

const maxRemoteIdentityBlob = 64 * 1024

// WindowsRemoteIdentityVault stores only user-bound DPAPI ciphertext on
// disk. The caller supplies a private, installation-specific data directory.
// This is not protection against malware running as the same Windows user.
type WindowsRemoteIdentityVault struct {
	path string
}

func NewWindowsRemoteIdentityVault(dataDir string) (*WindowsRemoteIdentityVault, error) {
	if !filepath.IsAbs(dataDir) {
		return nil, remoteconnect.ErrIdentityVault
	}
	return &WindowsRemoteIdentityVault{path: filepath.Join(dataDir, "remoteconnect-identity.dpapi")}, nil
}

func (v *WindowsRemoteIdentityVault) Load(ctx context.Context) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	info, err := os.Lstat(v.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, remoteconnect.ErrIdentityMissing
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maxRemoteIdentityBlob {
		return nil, remoteconnect.ErrIdentityVault
	}
	f, err := os.Open(v.path)
	if err != nil {
		return nil, remoteconnect.ErrIdentityVault
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxRemoteIdentityBlob+1))
	if err != nil || len(data) == 0 || len(data) > maxRemoteIdentityBlob {
		return nil, remoteconnect.ErrIdentityVault
	}
	return remoteIdentityDPAPI(data, false)
}

// Create encrypts before touching disk and publishes without replacement.
// A temporary encrypted file is flushed before the atomic same-volume move.
// Existing/corrupt identities are never overwritten implicitly.
func (v *WindowsRemoteIdentityVault) Create(ctx context.Context, payload []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	data, err := remoteIdentityDPAPI(payload, true)
	if err != nil {
		return err
	}
	dir := filepath.Dir(v.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return remoteconnect.ErrIdentityVault
	}
	tmp, err := os.CreateTemp(dir, ".remoteconnect-*.tmp")
	if err != nil {
		return remoteconnect.ErrIdentityVault
	}
	defer os.Remove(tmp.Name())
	n, writeErr := tmp.Write(data)
	syncErr := tmp.Sync()
	closeErr := tmp.Close()
	if writeErr != nil || n != len(data) || syncErr != nil || closeErr != nil {
		return remoteconnect.ErrIdentityVault
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	from, err := windows.UTF16PtrFromString(tmp.Name())
	if err != nil {
		return remoteconnect.ErrIdentityVault
	}
	to, err := windows.UTF16PtrFromString(v.path)
	if err != nil {
		return remoteconnect.ErrIdentityVault
	}
	// Do not specify REPLACE_EXISTING or COPY_ALLOWED.
	err = windows.MoveFileEx(from, to, windows.MOVEFILE_WRITE_THROUGH)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) || errors.Is(err, windows.ERROR_FILE_EXISTS) {
		return remoteconnect.ErrIdentityExists
	}
	if err != nil {
		return remoteconnect.ErrIdentityVault
	}
	return nil
}

func remoteIdentityDPAPI(data []byte, protect bool) ([]byte, error) {
	if len(data) == 0 || len(data) > maxRemoteIdentityBlob {
		return nil, remoteconnect.ErrIdentityVault
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	var err error
	if protect {
		// Default scope is the current user, never LOCAL_MACHINE.
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	} else {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	}
	runtime.KeepAlive(data)
	if out.Data != nil {
		defer func() {
			_, _ = windows.LocalFree(windows.Handle(uintptr(unsafe.Pointer(out.Data))))
		}()
	}
	if err != nil || out.Data == nil || out.Size == 0 || out.Size > maxRemoteIdentityBlob {
		return nil, remoteconnect.ErrIdentityVault
	}
	view := unsafe.Slice(out.Data, int(out.Size))
	result := append([]byte(nil), view...)
	clear(view)
	return result, nil
}

var _ remoteconnect.IdentityVault = (*WindowsRemoteIdentityVault)(nil)
