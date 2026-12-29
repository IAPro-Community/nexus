//go:build darwin

package security

import (
	"context"
	"errors"
	"strings"
	"sync"
	"unsafe"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
	"github.com/ebitengine/purego"
)

var errRemoteIdentityMissing = remoteconnect.ErrIdentityMissing
var errKeychainUnavailable = errors.New("native Keychain unavailable")

func nativeRemoteKeyringMissing(err error) bool { return errors.Is(err, errRemoteIdentityMissing) }

// Resolve both frameworks once. The symbols and CF constants live for the
// lifetime of the process. There is deliberately no update API.
type keychainAPI struct {
	text                                                    func(uintptr, string, uint32) uintptr
	data                                                    func(uintptr, *byte, int) uintptr
	length                                                  func(uintptr) int
	bytes                                                   func(uintptr) *byte
	dictionary                                              func(uintptr, *uintptr, *uintptr, int, uintptr, uintptr) uintptr
	release                                                 func(uintptr)
	add, lookup                                             func(uintptr, *uintptr) int32
	remove                                                  func(uintptr) int32
	class, password, service, account, value, wantData, yes uintptr
}

var loadKeychain = sync.OnceValues(func() (*keychainAPI, error) {
	open := func(name string) (uintptr, error) {
		return purego.Dlopen("/System/Library/Frameworks/"+name+".framework/"+name, purego.RTLD_NOW|purego.RTLD_LOCAL)
	}
	cf, err := open("CoreFoundation")
	if err != nil {
		return nil, errKeychainUnavailable
	}
	sec, err := open("Security")
	if err != nil {
		return nil, errKeychainUnavailable
	}
	api := new(keychainAPI)
	var copyPointer func(*uintptr, uintptr, uintptr) uintptr
	for _, fn := range []struct {
		lib  uintptr
		name string
		dest any
	}{
		{purego.RTLD_DEFAULT, "memcpy", &copyPointer},
		{cf, "CFStringCreateWithCString", &api.text}, {cf, "CFDataCreate", &api.data},
		{cf, "CFDataGetLength", &api.length}, {cf, "CFDataGetBytePtr", &api.bytes},
		{cf, "CFDictionaryCreate", &api.dictionary}, {cf, "CFRelease", &api.release},
		{sec, "SecItemAdd", &api.add}, {sec, "SecItemCopyMatching", &api.lookup}, {sec, "SecItemDelete", &api.remove},
	} {
		address, err := purego.Dlsym(fn.lib, fn.name)
		if err != nil || address == 0 {
			return nil, errKeychainUnavailable
		}
		purego.RegisterFunc(fn.dest, address)
	}
	// dlsym on an exported CF reference returns its address, not its value.
	for name, ref := range map[string]*uintptr{
		"kSecClass": &api.class, "kSecClassGenericPassword": &api.password,
		"kSecAttrService": &api.service, "kSecAttrAccount": &api.account,
		"kSecValueData": &api.value, "kSecReturnData": &api.wantData, "kCFBooleanTrue": &api.yes,
	} {
		lib := sec
		if name == "kCFBooleanTrue" {
			lib = cf
		}
		address, err := purego.Dlsym(lib, name)
		if err != nil || address == 0 {
			return nil, errKeychainUnavailable
		}
		copyPointer(ref, address, unsafe.Sizeof(*ref))
		if *ref == 0 {
			return nil, errKeychainUnavailable
		}
	}
	return api, nil
})

type darwinVault struct {
	*keychainAPI
	serviceName string
}

func openNativeIdentityKeyring(service string) (identityKeyring, error) {
	api, err := loadKeychain()
	if err != nil {
		return nil, err
	}
	return &darwinVault{api, service}, nil
}
func (*darwinVault) Close() error { return nil }

func (v *darwinVault) query(ctx context.Context, account string, extraKey, extraValue uintptr, run func(uintptr) int32) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	const utf8 = 0x08000100
	keys := []uintptr{v.class, v.service, v.account}
	values := []uintptr{v.password}
	for _, s := range []string{v.serviceName, account} {
		if s == "" || strings.ContainsRune(s, 0) {
			return errKeychainUnavailable
		}
		value := v.text(0, s, utf8)
		if value == 0 {
			return errKeychainUnavailable
		}
		defer v.release(value)
		values = append(values, value)
	}
	if extraKey != 0 {
		keys = append(keys, extraKey)
		values = append(values, extraValue)
	}
	// Borrow CF objects through the synchronous call and release in reverse order.
	dict := v.dictionary(0, &keys[0], &values[0], len(keys), 0, 0)
	if dict == 0 {
		return errKeychainUnavailable
	}
	defer v.release(dict)
	switch run(dict) {
	case 0:
		return nil
	case -25299:
		return remoteconnect.ErrIdentityExists // errSecDuplicateItem
	case -25300:
		return errRemoteIdentityMissing // errSecItemNotFound
	default:
		return errKeychainUnavailable
	}
}

func (v *darwinVault) Set(ctx context.Context, account string, b []byte) error {
	if len(b) == 0 || len(b) > remoteIdentityMaxBytes {
		return errKeychainUnavailable
	}
	data := v.data(0, &b[0], len(b))
	if data == 0 {
		return errKeychainUnavailable
	}
	defer v.release(data)
	return v.query(ctx, account, v.value, data, func(q uintptr) int32 { return v.add(q, nil) })
}

func (v *darwinVault) Get(ctx context.Context, account string) ([]byte, error) {
	var data uintptr
	err := v.query(ctx, account, v.wantData, v.yes, func(q uintptr) int32 { return v.lookup(q, &data) })
	if data != 0 {
		defer v.release(data)
	}
	if err != nil {
		return nil, err
	}
	if data == 0 {
		return nil, errKeychainUnavailable
	}
	n := v.length(data)
	if n < 1 || n > remoteIdentityMaxBytes {
		return nil, errKeychainUnavailable
	}
	ptr := v.bytes(data)
	if ptr == nil {
		return nil, errKeychainUnavailable
	}
	return append([]byte(nil), unsafe.Slice(ptr, n)...), nil
}
