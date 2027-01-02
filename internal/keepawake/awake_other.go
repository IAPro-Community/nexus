//go:build !linux && !darwin && !windows

package keepawake

import "errors"

func acquire(string) (func(), error) {
	return nil, errors.New("keeping the computer awake is not supported on this system")
}
