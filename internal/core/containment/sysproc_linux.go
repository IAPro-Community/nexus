//go:build linux

package containment

import "syscall"

// detachedSysProcAttr returns attributes that make a helper child start in its
// own session, the strongest detachment a provider can attempt without a second
// namespace. It exists so tests can prove that detachment does not escape the
// supervisor's subtree.
func detachedSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setsid: true}
}
