package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"

	"github.com/go-vgo/robotgo"
)

type request struct {
	ID     int                    `json:"id"`
	Method string                 `json:"method"`
	Params map[string]interface{} `json:"params"`
}

type response struct {
	ID     int         `json:"id"`
	Result interface{} `json:"result,omitempty"`
	Error  string      `json:"error,omitempty"`
}

type mousePosition struct {
	X int `json:"x"`
	Y int `json:"y"`
}

var gamepad = gamepadController{create: newGamepad}

func main() {
	defer gamepad.close()
	scanner := bufio.NewScanner(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	for scanner.Scan() {
		line := scanner.Bytes()
		var req request
		if err := json.Unmarshal(line, &req); err != nil {
			_ = writeResponse(writer, response{Error: fmt.Sprintf("invalid JSON request: %v", err)})
			continue
		}
		resp := handleRequest(req)
		if err := writeResponse(writer, resp); err != nil {
			fmt.Fprintf(os.Stderr, "failed to write response: %v\n", err)
			return
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "stdin scanner error: %v\n", err)
	}
}

func writeResponse(writer *bufio.Writer, resp response) error {
	bytes, err := json.Marshal(resp)
	if err != nil {
		return err
	}
	if _, err := writer.Write(bytes); err != nil {
		return err
	}
	if err := writer.WriteByte('\n'); err != nil {
		return err
	}
	return writer.Flush()
}

func handleRequest(req request) response {
	resp := response{ID: req.ID}
	switch req.Method {
	case "setMouseLocation":
		x, err := intParam(req.Params, "x")
		if err != nil {
			resp.Error = err.Error()
			return resp
		}
		y, err := intParam(req.Params, "y")
		if err != nil {
			resp.Error = err.Error()
			return resp
		}
		robotgo.Move(x, y)
		resp.Result = map[string]bool{"ok": true}
		return resp
	case "moveMouseRelative":
		x, err := intParam(req.Params, "x")
		if err != nil {
			resp.Error = err.Error()
			return resp
		}
		y, err := intParam(req.Params, "y")
		if err != nil {
			resp.Error = err.Error()
			return resp
		}
		robotgo.MoveRelative(x, y)
		resp.Result = map[string]bool{"ok": true}
		return resp
	case "getMouseLocation":
		x, y := robotgo.Location()
		resp.Result = mousePosition{X: x, Y: y}
		return resp
	case "click":
		button, err := buttonParam(req.Params)
		if err != nil {
			resp.Error = err.Error()
			return resp
		}
		robotgo.Click(button, false)
		resp.Result = map[string]bool{"ok": true}
		return resp
	case "mouseDown":
		button, err := buttonParam(req.Params)
		if err != nil {
			resp.Error = err.Error()
			return resp
		}
		robotgo.Toggle(button, "down")
		resp.Result = map[string]bool{"ok": true}
		return resp
	case "mouseUp":
		button, err := buttonParam(req.Params)
		if err != nil {
			resp.Error = err.Error()
			return resp
		}
		robotgo.Toggle(button, "up")
		resp.Result = map[string]bool{"ok": true}
		return resp
	case "ensureCursorVisibility":
		if err := ensureCursorVisibility(); err != nil {
			resp.Error = err.Error()
			return resp
		}
		resp.Result = map[string]bool{"ok": true}
		return resp
	case "connectGamepad", "disconnectGamepad", "gamepadButton", "gamepadStick":
		var err error
		switch req.Method {
		case "connectGamepad":
			err = gamepad.open()
		case "disconnectGamepad":
			err = gamepad.close()
		case "gamepadButton":
			name, nameErr := stringParam(req.Params, "button")
			pressed, pressedOK := req.Params["pressed"].(bool)
			if nameErr != nil {
				err = nameErr
			} else if !pressedOK {
				err = fmt.Errorf("param pressed must be a boolean")
			} else {
				err = gamepad.button(name, pressed)
			}
		case "gamepadStick":
			name, nameErr := stringParam(req.Params, "stick")
			x, xOK := req.Params["x"].(float64)
			y, yOK := req.Params["y"].(float64)
			if nameErr != nil {
				err = nameErr
			} else if !xOK || !yOK {
				err = fmt.Errorf("params x and y must be numbers")
			} else {
				err = gamepad.stick(name, x, y)
			}
		}
		if err != nil {
			resp.Error = err.Error()
		} else {
			resp.Result = map[string]bool{"ok": true}
		}
		return resp
	case "ping":
		resp.Result = map[string]bool{"ok": true}
		return resp
	default:
		resp.Error = fmt.Sprintf("unsupported method: %s", req.Method)
		return resp
	}
}

func stringParam(params map[string]interface{}, key string) (string, error) {
	value, ok := params[key].(string)
	if !ok {
		return "", fmt.Errorf("param %s must be a string", key)
	}
	return value, nil
}

func intParam(params map[string]interface{}, key string) (int, error) {
	if params == nil {
		return 0, fmt.Errorf("missing params")
	}
	value, ok := params[key]
	if !ok {
		return 0, fmt.Errorf("missing param: %s", key)
	}
	number, ok := value.(float64)
	if !ok {
		return 0, fmt.Errorf("param %s must be a number", key)
	}
	return int(number), nil
}

func buttonParam(params map[string]interface{}) (string, error) {
	if params == nil {
		return "", fmt.Errorf("missing params")
	}
	value, ok := params["button"]
	if !ok {
		return "", fmt.Errorf("missing param: button")
	}
	button, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("param button must be a string")
	}
	switch button {
	case "left", "right":
		return button, nil
	case "middle":
		return "center", nil // robotgo calls the middle button "center"
	default:
		return "", fmt.Errorf("invalid button: %s", button)
	}
}
