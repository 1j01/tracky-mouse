package main

import (
	"errors"
	"math"
	"testing"
)

type fakeGamepad struct {
	name    string
	pressed bool
	x, y    float64
	closed  bool
}

func (device *fakeGamepad) button(name string, pressed bool) error {
	device.name, device.pressed = name, pressed
	return nil
}

func (device *fakeGamepad) stick(name string, x, y float64) error {
	device.name, device.x, device.y = name, x, y
	return nil
}

func (device *fakeGamepad) close() error {
	device.closed = true
	return nil
}

func TestGamepadController(t *testing.T) {
	device := &fakeGamepad{}
	controller := gamepadController{create: func() (gamepadBackend, error) { return device, nil }}
	if err := controller.button("a", true); err == nil {
		t.Fatal("expected disconnected error")
	}
	if err := controller.open(); err != nil {
		t.Fatal(err)
	}
	if err := controller.open(); err == nil {
		t.Fatal("expected duplicate open error")
	}
	if err := controller.button("a", true); err != nil || device.name != "a" || !device.pressed {
		t.Fatalf("button was not forwarded: %v", err)
	}
	if err := controller.stick("left", -1, 0.5); err != nil || device.name != "left" || device.x != -1 || device.y != 0.5 {
		t.Fatalf("stick was not forwarded: %v", err)
	}
	for _, err := range []error{controller.button("unknown", true), controller.stick("unknown", 0, 0), controller.stick("left", 2, 0), controller.stick("left", math.NaN(), 0)} {
		if err == nil {
			t.Fatal("expected invalid input error")
		}
	}
	if err := controller.close(); err != nil || !device.closed {
		t.Fatalf("device was not closed: %v", err)
	}
	if err := controller.close(); err != nil {
		t.Fatal(err)
	}
}

func TestGamepadOpenFailure(t *testing.T) {
	controller := gamepadController{create: func() (gamepadBackend, error) { return nil, errors.New("unavailable") }}
	if err := controller.open(); err == nil || controller.device != nil {
		t.Fatal("expected creation failure without a connected device")
	}
}

func TestGamepadRequests(t *testing.T) {
	previous := gamepad
	defer func() { gamepad = previous }()
	device := &fakeGamepad{}
	gamepad = gamepadController{create: func() (gamepadBackend, error) { return device, nil }}

	requests := []request{
		{ID: 1, Method: "connectGamepad"},
		{ID: 2, Method: "gamepadButton", Params: map[string]interface{}{"button": "a", "pressed": true}},
		{ID: 3, Method: "gamepadStick", Params: map[string]interface{}{"stick": "right", "x": 0.5, "y": -1.0}},
		{ID: 4, Method: "disconnectGamepad"},
	}
	for _, req := range requests {
		resp := handleRequest(req)
		if resp.ID != req.ID || resp.Error != "" {
			t.Fatalf("request %s failed: %+v", req.Method, resp)
		}
	}
	if !device.pressed || device.name != "right" || device.x != 0.5 || device.y != -1 || !device.closed {
		t.Fatalf("requests not forwarded: %+v", device)
	}
	for _, req := range []request{
		{Method: "gamepadButton"},
		{Method: "gamepadButton", Params: map[string]interface{}{"button": "a", "pressed": "yes"}},
		{Method: "gamepadStick", Params: map[string]interface{}{"stick": "left", "x": 0.0}},
		{Method: "gamepadStick", Params: map[string]interface{}{"stick": "left", "x": 0.0, "y": 0.0}},
	} {
		if resp := handleRequest(req); resp.Error == "" {
			t.Fatalf("expected error for request: %+v", req)
		}
	}
}
