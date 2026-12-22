package main

import "github.com/bendahl/uinput"

type linuxGamepad struct {
	device uinput.Gamepad
}

func newGamepad() (gamepadBackend, error) {
	device, err := uinput.CreateGamepad("/dev/uinput", []byte("Tracky Mouse Gamepad"), 0x1209, 0x0001)
	if err != nil {
		return nil, err
	}
	return &linuxGamepad{device: device}, nil
}

func (gamepad *linuxGamepad) button(name string, pressed bool) error {
	buttons := map[string]int{
		"a": uinput.ButtonSouth, "b": uinput.ButtonEast, "x": uinput.ButtonWest, "y": uinput.ButtonNorth,
		"leftShoulder": uinput.ButtonBumperLeft, "rightShoulder": uinput.ButtonBumperRight,
		"leftTrigger": uinput.ButtonTriggerLeft, "rightTrigger": uinput.ButtonTriggerRight,
		"back": uinput.ButtonSelect, "start": uinput.ButtonStart, "guide": uinput.ButtonMode,
		"leftStick": uinput.ButtonThumbLeft, "rightStick": uinput.ButtonThumbRight,
		"dpadUp": uinput.ButtonDpadUp, "dpadDown": uinput.ButtonDpadDown,
		"dpadLeft": uinput.ButtonDpadLeft, "dpadRight": uinput.ButtonDpadRight,
	}
	if pressed {
		return gamepad.device.ButtonDown(buttons[name])
	}
	return gamepad.device.ButtonUp(buttons[name])
}

func (gamepad *linuxGamepad) stick(name string, x, y float64) error {
	if name == "left" {
		return gamepad.device.LeftStickMove(float32(x), float32(y))
	}
	return gamepad.device.RightStickMove(float32(x), float32(y))
}

func (gamepad *linuxGamepad) close() error {
	return gamepad.device.Close()
}
