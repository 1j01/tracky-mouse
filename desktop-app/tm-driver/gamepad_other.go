//go:build !windows && !linux

package main

import "fmt"

func newGamepad() (gamepadBackend, error) {
	return nil, fmt.Errorf("gamepad emulation is not supported on this platform")
}
