# tm-driver

Written in Go, using [robotgo](https://github.com/go-vgo/robotgo), this subprocess provides mouse control for the Tracky Mouse desktop application.

Previously Tracky Mouse used [serenade-driver](https://github.com/serenadeai/driver), a native Node.js module.

Compared to serenade-driver:
- No node-gyp! No compilation nightmares like C++ syntax errors showing up due to mismatched versions.
- This fixes an issue where mouse down+mouse up wouldn't properly click things (such as dropdowns) on macOS: [#102](https://github.com/1j01/tracky-mouse/issues/102)
- A separate process might avoid issues like [#69](https://github.com/1j01/tracky-mouse/issues/69) although that was already fixed before switching to tm-driver.
- A separate process could be elevated for Windows UI automation requirements... theoretically.
  - See docs for [Security Considerations for Assistive Technologies](https://learn.microsoft.com/windows/win32/winauto/uiauto-securityoverview), [Application Manifests](https://learn.microsoft.com/windows/win32/sbscs/application-manifests), which might be the same thing as [Assembly Manifests](https://learn.microsoft.com/windows/win32/sbscs/assembly-manifests), but is definitely different from the [App package manifest](https://learn.microsoft.com/uwp/schemas/appxpackage/appx-package-manifest) (.appxmanifest, which also includes [capability declarations](https://learn.microsoft.com/windows/apps/package-and-deploy/app-capability-declarations) for UI access, which I've already included), and [Authenticode digital signatures](https://learn.microsoft.com/windows-hardware/drivers/install/authenticode)
  - A key question is whether this requires coughing up cash to Microsoft for a code signing certificate. Allegedly I don't need to when uploading to the Microsoft Store. But so far I don't see anything that says this works with Microsoft's automatic signing when uploading to the Store.
    - Actually, apparently, [`uiAccess="true"` doesn't even work with MSIX](https://github.com/microsoft/WindowsAppSDK/issues/1669)
  - The main process maybe should be elevated too to be able to place the overlay window as "the topmost application in the z-order at any time", which maybe means this being a separate process isn't helpful to achieving full capability anyway.

## Build

The desktop app builds this Go binary automatically before `start`, `package`, `make`, and `publish`.

To build it manually:

```bash
npm run in-desktop-app -- npm run build-tm-driver
```

The output binary is written to `desktop-app/tm-driver/bin/`.

On Linux, one binary is built for each robotgo backend (`tracky-mouse-driver-x11`, `-wayland`, and `-libei`), and the desktop app picks one at runtime based on `XDG_SESSION_TYPE`, `WAYLAND_DISPLAY`, and `XDG_CURRENT_DESKTOP`: X11 sessions use `x11`, GNOME/KDE/etc. on Wayland use `libei`, and other Wayland compositors (wlroots-based) use `wayland`.

## Process Protocol

This helper process reads JSON-based requests from stdin (one JSON object per line)
and writes one JSON response per line to stdout.

Supported methods:
- `setMouseLocation` with params `{ "x": number, "y": number }`
- `moveMouseRelative` with params `{ "x": number, "y": number }`
- `ensureCursorVisibility` (Windows only)
- `getMouseLocation`
- `click` with params `{ "button": "left" | "right" | "middle" }`
- `mouseDown` with params `{ "button": "left" | "right" | "middle" }`
- `mouseUp` with params `{ "button": "left" | "right" | "middle" }`
- `connectGamepad` creates one virtual gamepad; calling it again before disconnecting returns an error.
- `gamepadButton` with params `{ "button": string, "pressed": boolean }`
- `gamepadStick` with params `{ "stick": "left" | "right", "x": number, "y": number }`
- `disconnectGamepad` removes the gamepad (also removed when stdin closes).
- `ping`

Gamepad buttons are `a`, `b`, `x`, `y`, `leftShoulder`, `rightShoulder`,
`leftTrigger`, `rightTrigger`, `back`, `start`, `guide`, `leftStick`,
`rightStick`, `dpadUp`, `dpadDown`, `dpadLeft`, and `dpadRight`. Triggers
are digital: they are either fully pressed or released. Stick coordinates range
from -1 to 1, with positive x pointing right and positive y pointing down.
Button and stick requests require a connected gamepad.

Gamepad emulation is available on Windows and Linux only. Windows requires the
[ViGEmBus driver](https://github.com/nefarius/ViGEmBus/releases) to be installed
separately. Linux requires access to `/dev/uinput`, normally configured through
a udev rule. The desktop app does not currently provide controls for the virtual
gamepad; these methods are available through the helper process protocol.

The locally patched copies of `vgamepad-go` v0.1.1 and `uinput` v1.7.0 in
`third_party` disable automatic Windows driver installation and fix a Windows
initialization error and the Linux gamepad's axis ranges.
