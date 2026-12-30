package keepawake

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32           = windows.NewLazySystemDLL("kernel32.dll")
	powerCreateRequest = kernel32.NewProc("PowerCreateRequest")
	powerSetRequest    = kernel32.NewProc("PowerSetRequest")
)

// reasonContext mirrors REASON_CONTEXT with a plain string reason; the padding
// covers the larger member of the union.
type reasonContext struct {
	version uint32
	flags   uint32
	text    *uint16
	_       [3]uintptr
}

const (
	reasonContextSimpleString  = 0x1
	powerRequestSystemRequired = 1
)

// The request belongs to a handle, so Windows drops it if Nexus exits.
func acquire(why string) (func(), error) {
	text, err := windows.UTF16PtrFromString(why)
	if err != nil {
		return nil, err
	}
	context := reasonContext{flags: reasonContextSimpleString, text: text}
	created, _, err := powerCreateRequest.Call(uintptr(unsafe.Pointer(&context)))
	handle := windows.Handle(created)
	if handle == windows.InvalidHandle {
		return nil, err
	}
	if ok, _, err := powerSetRequest.Call(created, powerRequestSystemRequired); ok == 0 {
		_ = windows.CloseHandle(handle)
		return nil, err
	}
	return func() { _ = windows.CloseHandle(handle) }, nil
}
