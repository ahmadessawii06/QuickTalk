<div align="center">

# QuickTalk

**Say it on screen when your mic is off.**

A lightweight Windows overlay for typing large, readable messages while you share your screen.<br>
Press a key, type, and everyone watching can read it. Press it again, and it's gone.

[![Platform: Windows 10 and 11](https://img.shields.io/badge/Windows-10%20%7C%2011-44cc44?style=flat-square&labelColor=141a15)](#getting-started)
[![Architecture: x64](https://img.shields.io/badge/Arch-x64-44cc44?style=flat-square&labelColor=141a15)](#getting-started)
[![Go 1.21 or later](https://img.shields.io/badge/Go-1.21%2B-44cc44?style=flat-square&logo=go&logoColor=white&labelColor=141a15)](go.mod)
[![No third-party Go modules](https://img.shields.io/badge/Go%20modules-none-44cc44?style=flat-square&labelColor=141a15)](go.mod)

**[Download for Windows](release/QuickTalk.exe)** &nbsp;·&nbsp; [Features](#key-features) &nbsp;·&nbsp; [Shortcuts](#keyboard-shortcuts) &nbsp;·&nbsp; [Architecture](#architecture) &nbsp;·&nbsp; [Build from source](#build-from-source)

<br>

<img src="docs/screenshots/main.png" alt="QuickTalk overlay showing a large text message on a dark background with a green border" width="800">

</div>

---

## Overview

You're sharing your screen with friends, your microphone is muted because the house is noisy, and you want to say something quick. Unmuting isn't worth it, and typing in the call's chat means leaving what you're doing.

QuickTalk puts a small text window on top of your screen instead. Press <kbd>F8</kbd>, type in large text, and press <kbd>F8</kbd> again to carry on. Because the message is on your screen, viewers see it in the stream itself.

It is a native Win32 application written in Go: one executable of about 2 MB, with no installer and no network code. The interface is in English, and the editor supports both left-to-right and right-to-left languages.

> [!TIP]
> Share your **entire screen**, not a single application window. QuickTalk is a separate window, so sharing only one app will normally leave it out.

## Key Features

| | Feature | What it does |
| :---: | --- | --- |
| ⚡ | **Global toggle** | Shows or hides the overlay from any app with one shortcut. |
| 🖱️ | **Keyboard or mouse** | The shortcut can be a key or the middle, back, or forward mouse button, with optional <kbd>Ctrl</kbd>, <kbd>Alt</kbd>, <kbd>Shift</kbd>, or <kbd>Win</kbd>. |
| 🔠 | **Large, adjustable text** | Font sizes from 18 to 80, changed from the keyboard or in Settings. |
| 🌐 | **Multilingual text** | Direction and alignment follow what you type, including lines that mix English and Arabic. |
| 📌 | **Always on top** | Pins the overlay above other windows, or lets it behave like a normal one. |
| 📋 | **Quick text actions** | Copies everything in one step, clears with undo, and counts characters and words as you type. |
| 📐 | **Ready-made sizes** | Switches between Default, Medium, Large, and Full width in one click. |
| 🎛️ | **Saved preferences** | Remembers window size, font size, shortcut, pinning, and whether to start hidden. |
| 🔒 | **Local by design** | Makes no network requests and never writes your message to disk. |

## Application Preview

<div align="center">

<img src="docs/screenshots/settings.png" alt="QuickTalk settings window with four size presets, a text size field, a shortcut box, and on/off switches" width="460">

<sub><b>Settings.</b> Size presets, text size, shortcut, startup behavior, and pinning.</sub>

</div>

## Getting Started

**You need:** 64-bit Windows 10 or 11.

1. Download [`QuickTalk.exe`](release/QuickTalk.exe) from the [`release`](release) folder.
2. Run it. There is nothing to install.
3. Type your message, then press <kbd>F8</kbd> to hide or show the window.

> [!NOTE]
> The executable is not code-signed, so Windows may show a warning the first time you run it. You can also [build it yourself](#build-from-source).

QuickTalk has no taskbar button. When it's hidden, use your shortcut to bring it back. To exit completely, press <kbd>Ctrl</kbd> + <kbd>Q</kbd> inside the window.

### Interface guide

| Button | Action |
| --- | --- |
| **Copy** | Copies all text |
| **Clear** | Clears the text; can be undone |
| **Pin** | Toggles always-on-top; green means on |
| **Hide** | Hides the window and keeps the text |
| **Settings** | Opens the settings window |

Drag the empty area of the header or footer to move the window.

## Keyboard Shortcuts

<kbd>F8</kbd> works from any application. The rest work while you're typing in QuickTalk.

| Shortcut | Action |
| --- | --- |
| <kbd>F8</kbd> | Show or hide the window (configurable) |
| <kbd>Esc</kbd> | Hide the window |
| <kbd>Ctrl</kbd> + <kbd>Shift</kbd> + <kbd>C</kbd> | Copy all text |
| <kbd>Ctrl</kbd> + <kbd>A</kbd> | Select all text |
| <kbd>Ctrl</kbd> + <kbd>L</kbd> | Clear the text |
| <kbd>Ctrl</kbd> + <kbd>Z</kbd> | Undo |
| <kbd>Ctrl</kbd> + <kbd>Shift</kbd> + <kbd>T</kbd> | Pin or unpin the window |
| <kbd>Ctrl</kbd> + <kbd>+</kbd> / <kbd>-</kbd> | Increase or decrease the font size |
| <kbd>Ctrl</kbd> + <kbd>,</kbd> | Open Settings |
| <kbd>Ctrl</kbd> + <kbd>Q</kbd> | Quit |

## Configuration

Change preferences in the Settings window. They are stored in `%AppData%\QuickTalk\settings.json`; no environment variables are used.

Settings offers four window sizes:

| Size | Dimensions at 100% scaling |
| --- | --- |
| **Default** | 660 × 230 |
| **Medium** | 860 × 280 |
| **Large** | 1100 × 360 |
| **Full width** | Width of the primary display × 230 |

For any other size, quit the app and edit `width` and `height` in the file.

| Key | Default | Accepted values |
| --- | :---: | --- |
| `width` | `660` | 260–2400, in pixels at 100% scaling |
| `height` | `230` | 120–1600, in pixels at 100% scaling |
| `full_width` | `false` | `true` spans the primary display and ignores `width` |
| `font_size` | `34` | 18–80 |
| `modifiers` | `0` | Sum of Alt `1`, Ctrl `2`, Shift `4`, Win `8` |
| `virtual_key` | `119` (F8) | A supported [Windows virtual-key code](https://learn.microsoft.com/windows/win32/inputdev/virtual-key-codes), in decimal |
| `always_on_top` | `true` | `true` or `false` |
| `start_hidden` | `false` | `true` or `false` |

If the file is missing or contains an invalid value, QuickTalk starts with the defaults. To reset everything, quit the app and delete the file.

## Tech Stack

| Layer | Technology |
| --- | --- |
| **Language** | Go 1.21+, standard library only, built without cgo |
| **Windowing and input** | Win32 API through `user32.dll` and `kernel32.dll` |
| **Drawing** | GDI (`gdi32.dll`) and GDI+ (`gdiplus.dll`), with a dark title bar through `dwmapi.dll` |
| **Text editing** | Windows Rich Edit (`Msftedit.dll`) in plain-text mode |
| **Storage** | A local JSON file |

## Architecture

QuickTalk runs as a single process with one Windows message loop. It calls system DLLs directly through Go's `syscall` package, so there is no UI framework, browser runtime, or background service.

```mermaid
flowchart LR
    KB["Keyboard shortcut"] -->|RegisterHotKey| LOOP["Windows message loop"]
    MS["Mouse button"] -->|Low-level mouse hook| LOOP
    LOOP --> MAIN["Overlay window"]
    LOOP --> SET["Settings window"]
    MAIN --> EDIT["Rich Edit control"]
    MAIN --> GDI["GDI and GDI+ drawing"]
    MAIN <--> CFG[("settings.json")]
    SET --> CFG
```

### How it works

1. **Startup.** A named mutex prevents a second copy from running. QuickTalk then loads the settings, reads the display scale, and creates the overlay in the center of the primary display's work area.
2. **Shortcut registration.** Keyboard shortcuts use `RegisterHotKey`. If the saved one is unavailable, QuickTalk tries <kbd>F8</kbd>, then <kbd>F9</kbd>. If neither works, the window stays visible so you can't lose access to it.
3. **Showing and hiding.** The shortcut changes the window's visibility and moves focus to the editor. The text stays in memory until you clear it or quit.
4. **Saving settings.** Values are validated and the new shortcut is registered before anything is saved. If registration fails, the current shortcut stays active.

### Design decisions

- **A separate path for mouse buttons.** `RegisterHotKey` doesn't cover them, so QuickTalk uses a `WH_MOUSE_LL` hook. It is installed only when a mouse shortcut is active or Settings is opened, then stays until exit. It acts only on the middle and side buttons.
- **Rich Edit for bidirectional text.** Windows handles Arabic shaping, mixed-direction layout, and multi-level undo, so the app doesn't need its own text engine.
- **Message text stays out of storage.** Only preferences are saved. Text leaves the window only when you copy it to the clipboard.

## Build from Source

**You need:** Windows, [Git](https://git-scm.com/), and [Go 1.21 or later](https://go.dev/dl/).

```bat
git clone https://github.com/ahmadessawii06/QuickTalk.git
cd QuickTalk
build.bat
```

In PowerShell, run the script as `.\build.bat`. It creates `QuickTalk.exe` in the project root, targeting 64-bit Windows, and waits for a key press when it finishes.

To build without the script, run this in PowerShell:

```powershell
$env:GOOS = "windows"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "0"
go build -trimpath -ldflags "-s -w -H windowsgui" -o QuickTalk.exe .
```

`build.bat` is the project's only script. There is currently no automated test suite.

## Project Structure

```text
QuickTalk/
├── main.go              Overlay window, editor, shortcuts, and saved preferences
├── settings.go          Settings window and its anti-aliased drawing
├── go.mod               Go module definition
├── build.bat            Windows build script
├── docs/
│   └── screenshots/     Images used in this README
└── release/
    └── QuickTalk.exe    Prebuilt 64-bit Windows executable
```

## Future Improvements

These are suggestions, not committed plans:

- A system tray icon for restoring and quitting the app
- Automated tests for settings validation and shortcut handling
- A CI workflow that builds and publishes signed releases

## Contributing

Bug reports and focused pull requests are welcome.

1. For larger changes, open an [issue](https://github.com/ahmadessawii06/QuickTalk/issues) first to discuss the approach.
2. Create a branch and format your code with `gofmt`.
3. Build with `build.bat`, then check the overlay, Settings, and both keyboard and mouse shortcuts.
4. Open a pull request describing the change. Include a screenshot if it affects the interface.

For bugs, include your Windows version, display scale, and the shortcut you were using.

## License

This repository doesn't currently include a license. Until one is added, no permission to reuse or redistribute the code is granted beyond what GitHub's terms allow.

## Author

Built by **Ahmad Essawii** · [@ahmadessawii06](https://github.com/ahmadessawii06)
