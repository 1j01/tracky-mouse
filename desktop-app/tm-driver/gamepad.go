package main

import (
	"fmt"
	"math"
)

type gamepadBackend interface {
	button(name string, pressed bool) error
	stick(name string, x, y float64) error
	close() error
}

type gamepadController struct {
	device gamepadBackend
	create func() (gamepadBackend, error)
}

func (controller *gamepadController) open() error {
	if controller.device != nil {
		return fmt.Errorf("gamepad is already connected")
	}
	device, err := controller.create()
	if err != nil {
		return err
	}
	controller.device = device
	return nil
}

func (controller *gamepadController) close() error {
	if controller.device == nil {
		return nil
	}
	err := controller.device.close()
	controller.device = nil
	return err
}

func (controller *gamepadController) button(name string, pressed bool) error {
	switch name {
	case "a", "b", "x", "y", "leftShoulder", "rightShoulder", "leftTrigger", "rightTrigger", "back", "start", "guide", "leftStick", "rightStick", "dpadUp", "dpadDown", "dpadLeft", "dpadRight":
	default:
		return fmt.Errorf("invalid gamepad button: %s", name)
	}
	if controller.device == nil {
		return fmt.Errorf("gamepad is not connected")
	}
	return controller.device.button(name, pressed)
}

func (controller *gamepadController) stick(name string, x, y float64) error {
	if name != "left" && name != "right" {
		return fmt.Errorf("invalid gamepad stick: %s", name)
	}
	if math.IsNaN(x) || math.IsNaN(y) || x < -1 || x > 1 || y < -1 || y > 1 {
		return fmt.Errorf("gamepad stick coordinates must be between -1 and 1")
	}
	if controller.device == nil {
		return fmt.Errorf("gamepad is not connected")
	}
	return controller.device.stick(name, x, y)
}
