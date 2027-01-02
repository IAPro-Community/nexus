package security

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
)

const (
	headlessVaultMagic      = "NXHV1"
	headlessVaultSealedFile = "remote-identity.sealed"
	headlessVaultKeyFile    = "remote-identity.key"
	headlessVaultKeyEnv     = "NEXUS_REMOTE_VAULT_KEY_FILE"
	headlessVaultKeyBytes   = 32
	headlessVaultNonceBytes = 12
	headlessVaultAADPrefix  = "iapro.nexus.remote.headless.v1:"
)

func headlessVaultPaths(dataDir, keyPath string) (cleanDir, sealed, key string, err error) {
	if !filepath.IsAbs(dataDir) {
		return "", "", "", remoteconnect.ErrIdentityVault
	}
	cleanDir, err = filepath.EvalSymlinks(filepath.Clean(dataDir))
	if err != nil {
		return "", "", "", remoteconnect.ErrIdentityVault
	}
	sealed = filepath.Join(cleanDir, headlessVaultSealedFile)
	if trimmed := strings.TrimSpace(keyPath); trimmed != "" {
		key = trimmed
	} else if envKey := strings.TrimSpace(os.Getenv(headlessVaultKeyEnv)); envKey != "" {
		key = envKey
	} else {
		key = filepath.Join(cleanDir, headlessVaultKeyFile)
	}
	if !filepath.IsAbs(key) {
		return "", "", "", remoteconnect.ErrIdentityVault
	}
	return cleanDir, sealed, key, nil
}

func checkStrictPrivateFile(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return remoteconnect.ErrIdentityVault
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("%w: file %s must have 0600 permissions", remoteconnect.ErrIdentityVault, filepath.Base(path))
	}
	return nil
}

func readHeadlessVaultKey(keyPath string) ([]byte, error) {
	if err := checkStrictPrivateFile(keyPath); err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, err
	}
	defer clear(raw)
	if len(raw) == headlessVaultKeyBytes {
		out := make([]byte, headlessVaultKeyBytes)
		copy(out, raw)
		return out, nil
	}
	trimmed := strings.TrimSpace(string(raw))
	if len(trimmed) == headlessVaultKeyBytes*2 {
		decoded, decErr := hex.DecodeString(trimmed)
		if decErr == nil && len(decoded) == headlessVaultKeyBytes {
			return decoded, nil
		}
	}
	return nil, remoteconnect.ErrIdentityVault
}

func writeAtomicPrivateFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-nx-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if runtime.GOOS != "windows" {
		if err := tmp.Chmod(0o600); err != nil {
			_ = tmp.Close()
			return err
		}
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	ok = true
	return nil
}

func encryptHeadlessPayload(cleanDir string, key, payload []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, headlessVaultNonceBytes)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	aad := []byte(headlessVaultAADPrefix + cleanDir)
	ciphertext := gcm.Seal(nil, nonce, payload, aad)
	out := make([]byte, 0, len(headlessVaultMagic)+len(nonce)+len(ciphertext))
	out = append(out, headlessVaultMagic...)
	out = append(out, nonce...)
	out = append(out, ciphertext...)
	return out, nil
}

func decryptHeadlessPayload(cleanDir string, key, blob []byte) ([]byte, error) {
	headerLen := len(headlessVaultMagic) + headlessVaultNonceBytes
	if len(blob) <= headerLen || string(blob[:len(headlessVaultMagic)]) != headlessVaultMagic {
		return nil, remoteconnect.ErrIdentityVault
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, remoteconnect.ErrIdentityVault
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, remoteconnect.ErrIdentityVault
	}
	nonce := blob[len(headlessVaultMagic):headerLen]
	ciphertext := blob[headerLen:]
	aad := []byte(headlessVaultAADPrefix + cleanDir)
	plaintext, err := gcm.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		return nil, remoteconnect.ErrIdentityVault
	}
	return plaintext, nil
}

// SealHeadlessRemoteIdentity explicitly seals an already-enrolled Remote
// Connect identity for headless/boot operation where the desktop OS keyring
// may remain locked. It writes both the 0600 key (when absent) and the 0600
// AES-256-GCM sealed envelope, then verifies decryption round-trip.
func SealHeadlessRemoteIdentity(ctx context.Context, dataDir string, payload []byte, keyPath string) (string, error) {
	if ctx == nil || ctx.Err() != nil || len(payload) == 0 || len(payload) > 64*1024 {
		return "", remoteconnect.ErrIdentityVault
	}
	cleanDir, sealedPath, resolvedKeyPath, err := headlessVaultPaths(dataDir, keyPath)
	if err != nil {
		return "", err
	}
	var key []byte
	if _, statErr := os.Lstat(resolvedKeyPath); statErr == nil {
		key, err = readHeadlessVaultKey(resolvedKeyPath)
		if err != nil {
			return "", err
		}
	} else if os.IsNotExist(statErr) {
		key = make([]byte, headlessVaultKeyBytes)
		if _, err := io.ReadFull(rand.Reader, key); err != nil {
			return "", err
		}
		if err := writeAtomicPrivateFile(resolvedKeyPath, key); err != nil {
			clear(key)
			return "", err
		}
	} else {
		return "", remoteconnect.ErrIdentityVault
	}
	defer clear(key)

	blob, err := encryptHeadlessPayload(cleanDir, key, payload)
	if err != nil {
		return "", err
	}
	if err := writeAtomicPrivateFile(sealedPath, blob); err != nil {
		return "", err
	}
	roundTrip, err := decryptHeadlessPayload(cleanDir, key, blob)
	if err != nil {
		return "", err
	}
	defer clear(roundTrip)
	if !bytes.Equal(roundTrip, payload) {
		return "", remoteconnect.ErrIdentityVault
	}
	return sealedPath, nil
}

// LoadHeadlessRemoteIdentity loads and decrypts the explicitly sealed identity.
func LoadHeadlessRemoteIdentity(ctx context.Context, dataDir, keyPath string) ([]byte, error) {
	if ctx == nil {
		return nil, remoteconnect.ErrIdentityVault
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	cleanDir, sealedPath, resolvedKeyPath, err := headlessVaultPaths(dataDir, keyPath)
	if err != nil {
		return nil, err
	}
	if err := checkStrictPrivateFile(sealedPath); err != nil {
		if os.IsNotExist(err) {
			return nil, remoteconnect.ErrIdentityMissing
		}
		return nil, err
	}
	key, err := readHeadlessVaultKey(resolvedKeyPath)
	if err != nil {
		return nil, err
	}
	defer clear(key)
	blob, err := os.ReadFile(sealedPath)
	if err != nil {
		return nil, remoteconnect.ErrIdentityVault
	}
	return decryptHeadlessPayload(cleanDir, key, blob)
}

// HasSealedHeadlessRemoteIdentity reports whether an explicit headless sealed
// envelope exists inside dataDir.
func HasSealedHeadlessRemoteIdentity(dataDir string) bool {
	_, sealedPath, _, err := headlessVaultPaths(dataDir, "")
	if err != nil {
		return false
	}
	info, err := os.Lstat(sealedPath)
	return err == nil && info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0
}

// RemoveSealedHeadlessRemoteIdentity removes the sealed envelope and default
// key file inside dataDir. It leaves any custom NEXUS_REMOTE_VAULT_KEY_FILE intact.
func RemoveSealedHeadlessRemoteIdentity(dataDir string) error {
	cleanDir, sealedPath, _, err := headlessVaultPaths(dataDir, "")
	if err != nil {
		return err
	}
	if err := os.Remove(sealedPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	defaultKey := filepath.Join(cleanDir, headlessVaultKeyFile)
	if err := os.Remove(defaultKey); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

type fallbackRemoteIdentityVault struct {
	primary remoteconnect.IdentityVault
	dataDir string
}

// NewFallbackRemoteIdentityVault prefers the primary OS keyring and falls back
// to the explicitly sealed headless vault ONLY when the OS keyring is locked or
// unavailable (ErrIdentityVault) and the operator opted into sealing.
func NewFallbackRemoteIdentityVault(primary remoteconnect.IdentityVault, dataDir string) remoteconnect.IdentityVault {
	return &fallbackRemoteIdentityVault{primary: primary, dataDir: dataDir}
}

func (v *fallbackRemoteIdentityVault) Load(ctx context.Context) ([]byte, error) {
	if v.primary != nil {
		payload, err := v.primary.Load(ctx)
		if err == nil {
			return payload, nil
		}
		if !errors.Is(err, remoteconnect.ErrIdentityVault) {
			return nil, err
		}
	}
	if !HasSealedHeadlessRemoteIdentity(v.dataDir) {
		return nil, remoteconnect.ErrIdentityVault
	}
	return LoadHeadlessRemoteIdentity(ctx, v.dataDir, "")
}

func (v *fallbackRemoteIdentityVault) Create(ctx context.Context, payload []byte) error {
	if v.primary == nil {
		return remoteconnect.ErrIdentityVault
	}
	return v.primary.Create(ctx, payload)
}
