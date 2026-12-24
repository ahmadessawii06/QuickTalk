![QuickTalk: mic off, message on. Big on-screen messages for screen sharing.](docs/images/hero-banner.jpg)

# 💬 QuickTalk

![Go](https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Windows](https://img.shields.io/badge/Windows-10%20%7C%2011-0078D4?style=for-the-badge)
![Win32 API](https://img.shields.io/badge/Win32-Native-1F7A33?style=for-the-badge)
![Dependencies](https://img.shields.io/badge/Dependencies-None-5B6EE1?style=for-the-badge)

> **Mic off. Message on.** 🔇

You're sharing your screen with your mic off because the house is noisy, and you want to say something quick. Press <kbd>F8</kbd>, type it in big text, and everyone watching can read it. Press <kbd>F8</kbd> again and it's gone.

[![Download for Windows](https://img.shields.io/badge/Download-QuickTalk_for_Windows-1F7A33?style=for-the-badge)](https://github.com/ahmadessawii06/QuickTalk/raw/main/release/QuickTalk.exe)

| 📦&nbsp;App&nbsp;size | 🧩&nbsp;Dependencies | 📐&nbsp;Window&nbsp;sizes | 🔠&nbsp;Text&nbsp;size | 🌐&nbsp;Network&nbsp;requests |
| :---: | :---: | :---: | :---: | :---: |
| **~2 MB** | **0** | **4** | **18–80** | **0** |

---

## ✨ Key Features

- ⚡ **One shortcut**: show or hide QuickTalk from any app.
- 🖱️ **Keyboard or mouse**: use a key, or the middle or side mouse buttons, with optional modifiers.
- 📐 **Ready-made sizes**: Default, Medium, Large, or the full width of your screen.
- 🌐 **Arabic and English**: text direction follows what you type, even in mixed lines.
- 📌 **Always on top**: keep it above other windows, or turn that off.
- 💾 **Remembers your setup**: size, text, shortcut, and startup choices are saved.
- 🔒 **Private**: no network requests, and your message is never written to disk.

## 🖥️ Inside QuickTalk

![QuickTalk window with a large text message](docs/screenshots/main.png)

| Button | What it does |
| --- | --- |
| 📋 **Copy** | Copies all the text. |
| 🧹 **Clear** | Clears the text. <kbd>Ctrl</kbd> + <kbd>Z</kbd> brings it back. |
| 📌 **Pin** | Keeps the window on top. Green means on. |
| 👀 **Hide** | Hides the window and keeps your text. |
| ⚙️ **Settings** | Opens the settings window. |

Drag the empty part of the top or bottom bar to move the window.

<details>
<summary><b>⚙️ See the settings</b></summary>

![QuickTalk settings: size presets, text size, shortcut, and on/off switches](docs/screenshots/settings.png)

</details>

---

## 🚀 Getting Started

**Requirements:** Windows 10 or 11, 64-bit

### 1️⃣ Download it

Get [`QuickTalk.exe`](https://github.com/ahmadessawii06/QuickTalk/raw/main/release/QuickTalk.exe) and run it. There is nothing to install.

> 🛡️ The app isn't code-signed, so Windows may show a warning the first time.

### 2️⃣ Share your entire screen

QuickTalk is a separate window. If you share only one app, viewers normally won't see it.

### 3️⃣ Press F8 and type

Press <kbd>F8</kbd> again when you're done. QuickTalk has no taskbar button, so this shortcut is also how you bring it back.

## ⌨️ Shortcuts

| Shortcut | What it does |
| :---: | --- |
| <kbd>F8</kbd> | ⚡ Show or hide the window (you can change it) |
| <kbd>Esc</kbd> | 👀 Hide the window |
| <kbd>Ctrl</kbd> + <kbd>Shift</kbd> + <kbd>C</kbd> | 📋 Copy all text |
| <kbd>Ctrl</kbd> + <kbd>A</kbd> | 📝 Select all text |
| <kbd>Ctrl</kbd> + <kbd>L</kbd> | 🧹 Clear the text |
| <kbd>Ctrl</kbd> + <kbd>Z</kbd> | ↩️ Undo |
| <kbd>Ctrl</kbd> + <kbd>Shift</kbd> + <kbd>T</kbd> | 📌 Pin or unpin |
| <kbd>Ctrl</kbd> + <kbd>+</kbd> / <kbd>-</kbd> | 🔍 Bigger or smaller text |
| <kbd>Ctrl</kbd> + <kbd>,</kbd> | ⚙️ Open Settings |
| <kbd>Ctrl</kbd> + <kbd>Q</kbd> | 🚪 Quit |

*<kbd>F8</kbd> works from any app. The rest work while you're typing in QuickTalk.*

---

## ⚙️ How It Works

```text
Shortcut → Windows message loop → Show or hide the window → Type in the Rich Edit box
```

| Part | How it's done |
| --- | --- |
| ⌨️&nbsp;Keyboard&nbsp;shortcut | `RegisterHotKey`. If yours is taken, it tries F8, then F9. |
| 🖱️&nbsp;Mouse&nbsp;shortcut | A low-level mouse hook that acts only on the middle and side buttons. |
| 📝&nbsp;Text | The Windows Rich Edit control, which handles Arabic, mixed text, and undo. |
| 🎨&nbsp;Drawing | GDI, plus GDI+ for the smooth corners in Settings. |
| 💾&nbsp;Settings | A small JSON file in `%AppData%\QuickTalk`. |

🧠 There is no UI framework. Go calls the Windows DLLs directly: [`main.go`](main.go) · [`settings.go`](settings.go)

<details>
<summary><b>🔧 Edit the settings file</b></summary>

Quit QuickTalk first, then edit `%AppData%\QuickTalk\settings.json`. If a value is invalid, the app starts with the defaults.

| Key | Default | Accepted values |
| --- | :---: | --- |
| `width` | `660` | 260–2400 pixels at 100% scaling |
| `height` | `230` | 120–1600 pixels at 100% scaling |
| `full_width` | `false` | `true` uses the full screen width and ignores `width` |
| `font_size` | `34` | 18–80 |
| `modifiers` | `0` | Sum of Alt `1`, Ctrl `2`, Shift `4`, Win `8` |
| `virtual_key` | `119` (F8) | A supported [Windows key code](https://learn.microsoft.com/windows/win32/inputdev/virtual-key-codes), in decimal |
| `always_on_top` | `true` | `true` or `false` |
| `start_hidden` | `false` | `true` or `false` |

</details>

## 🛠️ Build It Yourself

**Requirements:** Windows · Git · [Go 1.21+](https://go.dev/dl/)

```powershell
git clone https://github.com/ahmadessawii06/QuickTalk.git
cd QuickTalk
.\build.bat
```

🎉 `QuickTalk.exe` appears in the project folder.

## 📁 Project Structure

```text
QuickTalk/
├── main.go         # Main window, editor and shortcuts
├── settings.go     # Settings window
├── build.bat       # One-step build
├── go.mod          # Go module
├── release/        # Ready-to-run QuickTalk.exe
└── docs/           # Banner and screenshots
```

## ⚠️ Limitations

- Windows only, and the interface is in English.
- One QuickTalk window can run at a time.
- Your text is lost when you quit, because it is never saved.
- There are no automated tests yet.

---

## 👤 Developer

Built by **Ahmad Essawii** · [@ahmadessawii06](https://github.com/ahmadessawii06)

## 🌱 Help QuickTalk Grow

Found QuickTalk useful? A ⭐ helps others discover it.

- ⭐ [Star the repo](https://github.com/ahmadessawii06/QuickTalk)
- 🐛 [Report a bug or suggest a feature](https://github.com/ahmadessawii06/QuickTalk/issues)
- 🔧 [Open a pull request](https://github.com/ahmadessawii06/QuickTalk/pulls)

**Press a key. Say it big. Carry on.**
