package main

import (
	"github.com/CB2Moon/vgamepad-go/pkg/commons"
	"github.com/CB2Moon/vgamepad-go/pkg/vgamepad"
)

type windowsGamepad struct {
	device *vgamepad.VX360Gamepad
}

func newGamepad() (gamepadBackend, error) {
	device, err := vgamepad.NewVX360Gamepad()
	if err != nil {
		return nil, err
	}
	return &windowsGamepad{device: device}, nil
}

func (gamepad *windowsGamepad) button(name string, pressed bool) error {
	buttons := map[string]commons.XUSBButton{
		"a": commons.XUSB_GAMEPAD_A, "b": commons.XUSB_GAMEPAD_B,
		"x": commons.XUSB_GAMEPAD_X, "y": commons.XUSB_GAMEPAD_Y,
		"leftShoulder": commons.XUSB_GAMEPAD_LEFT_SHOULDER, "rightShoulder": commons.XUSB_GAMEPAD_RIGHT_SHOULDER,
		"back": commons.XUSB_GAMEPAD_BACK, "start": commons.XUSB_GAMEPAD_START, "guide": commons.XUSB_GAMEPAD_GUIDE,
		"leftStick": commons.XUSB_GAMEPAD_LEFT_THUMB, "rightStick": commons.XUSB_GAMEPAD_RIGHT_THUMB,
		"dpadUp": commons.XUSB_GAMEPAD_DPAD_UP, "dpadDown": commons.XUSB_GAMEPAD_DPAD_DOWN,
		"dpadLeft": commons.XUSB_GAMEPAD_DPAD_LEFT, "dpadRight": commons.XUSB_GAMEPAD_DPAD_RIGHT,
	}
	if name == "leftTrigger" || name == "rightTrigger" {
		var value uint8
		if pressed {
			value = 255
		}
		if name == "leftTrigger" {
			gamepad.device.LeftTrigger(value)
		} else {
			gamepad.device.RightTrigger(value)
		}
	} else if pressed {
		gamepad.device.PressButton(buttons[name])
	} else {
		gamepad.device.ReleaseButton(buttons[name])
	}
	return gamepad.device.Update()
}

func (gamepad *windowsGamepad) stick(name string, x, y float64) error {
	if name == "left" {
		gamepad.device.LeftJoystickFloat(x, -y)
	} else {
		gamepad.device.RightJoystickFloat(x, -y)
	}
	return gamepad.device.Update()
}

func (gamepad *windowsGamepad) close() error {
	gamepad.device.Close()
	return nil
}
