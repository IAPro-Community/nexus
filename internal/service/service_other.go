//go:build !linux && !darwin && !windows

package service

import (
	"context"
	"errors"
	"runtime"
)

func Install(context.Context, Config) (Status, error) {
	return Status{}, errors.New("background service installation is not supported on this platform")
}

func Uninstall(context.Context) error {
	return errors.New("background service removal is not supported on this platform")
}

func Restart(context.Context) error {
	return errors.New("background service restart is not supported on this platform")
}

func GetStatus(context.Context) Status {
	return Status{
		Supported:      false,
		Platform:       runtime.GOOS,
		Manager:        "unsupported",
		InstallCommand: DefaultInstallCommand(),
	}
}

// ProtectSessionsOnStart is only needed for systemd, which ends the whole
// control group of a service.
func ProtectSessionsOnStart(context.Context) error { return nil }
