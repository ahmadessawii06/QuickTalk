package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf8"
	"unsafe"
)

var u = syscall.NewLazyDLL("user32.dll")
var g = syscall.NewLazyDLL("gdi32.dll")
var k = syscall.NewLazyDLL("kernel32.dll")

func call(d *syscall.LazyDLL, n string, a ...uintptr) uintptr {
	r, _, _ := d.NewProc(n).Call(a...)
	return r
}
func U(n string, a ...uintptr) uintptr { return call(u, n, a...) }
func G(n string, a ...uintptr) uintptr { return call(g, n, a...) }

var strings16 = map[string][]uint16{}

func S(s string) uintptr {
	b, ok := strings16[s]
	if !ok {
		b, _ = syscall.UTF16FromString(s)
		strings16[s] = b
	}
	return uintptr(unsafe.Pointer(&b[0]))
}
func P(p unsafe.Pointer) uintptr  { return uintptr(p) }
func neg(n int) uintptr           { return uintptr(-n) }
func rgb(r, g, b uintptr) uintptr { return r | g<<8 | b<<16 }

type pt struct{ X, Y int32 }
type rc struct{ L, T, R, B int32 }
type message struct {
	H       uintptr
	M       uint32
	W, L    uintptr
	Time    uint32
	Pt      pt
	Private uint32
}
type wc struct {
	Size, Style                                   uint32
	Proc                                          uintptr
	Extra1, Extra2                                int32
	Instance, Icon, Cursor, Bg, Menu, Name, Small uintptr
}
type paint struct {
	DC                 uintptr
	Erase              int32
	R                  rc
	Restore, IncUpdate int32
	Reserved           [32]byte
}

var h, e, old, bg, edge, fieldBrush, buttonBrush, accentBrush uintptr
var titleFont, smallFont uintptr
var copyButton, clearButton, pinButton, hideButton uintptr
var countText = ""

const appName = "QuickTalk"

const accent = 0x44ff44      // COLORREF: #44FF44
const surface = 0x151a14     // RGB #141A15
const fieldColor = 0x101510  // RGB #101510
const buttonColor = 0x263026 // RGB #263026
const ink = 0xeaf5ea
const muted = 0x9db49d
const idSettings = 101
const idCopy = 102
const idClear = 103
const idPin = 104
const idHide = 105

var hot bool
var mouseHook uintptr
var swallowedMouse [7]bool

const mouseCaptureMessage = 0x8001
const mouseToggleMessage = 0x8002

var activeID uintptr = 1
var activeMod, activeVK uintptr
var settingsButton, settingsWindow, instance uintptr
var widthEdit, heightEdit, fontEdit, shortcutEdit, shortcutOld uintptr
var pendingMod, pendingVK uintptr
var uiFont uintptr
var cfg = defaults()
var size = 34
var scale = 96
var ww, hh int
var event message
var klass wc

func px(n int) int { return (n*scale + 48) / 96 }
func show() {
	U("ShowWindow", h, 5)
	z := ^uintptr(0)
	if !cfg.Pinned {
		z = ^uintptr(1)
	}
	U("SetWindowPos", h, z, 0, 0, 0, 0, 3|0x40)
	U("SetForegroundWindow", h)
	U("SetFocus", e)
}
func conceal() {
	if hot {
		U("ShowWindow", h, 0)
	} else {
		alert(h, "Choose an available shortcut in Settings before hiding the window.", 0x30)
	}
}
func reset() {
	if U("GetWindowTextLengthW", e) != 0 {
		U("SendMessageW", e, 0xb1, 0, ^uintptr(0))
		U("SendMessageW", e, 0xc2, 1, S("")) // undoable replacement
	}
	updateCount()
	U("SetFocus", e)
}
func editorText() string {
	n := U("GetWindowTextLengthW", e)
	if n == 0 {
		return ""
	}
	b := make([]uint16, n+1)
	U("GetWindowTextW", e, P(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return syscall.UTF16ToString(b)
}
func updateCount() {
	t := editorText()
	countText = fmt.Sprintf("Characters: %d  ·  Words: %d", utf8.RuneCountInString(t), len(strings.Fields(t)))
	if hot && ww >= px(590) {
		countText += "   |   Show or hide: " + shortcutName(activeMod, activeVK)
	}
	if ww < px(410) {
		countText = fmt.Sprintf("Characters: %d", utf8.RuneCountInString(t))
	}
	r := rc{int32(px(12)), int32(hh - px(34)), int32(ww - px(151)), int32(hh - px(4))}
	U("InvalidateRect", h, P(unsafe.Pointer(&r)), 0)
}
func copyAll() {
	if U("GetWindowTextLengthW", e) == 0 {
		U("SetFocus", e)
		return
	}
	var sel rc                                              // first two LONGs are CHARRANGE
	U("SendMessageW", e, 0x434, 0, P(unsafe.Pointer(&sel))) // EM_EXGETSEL
	U("SendMessageW", e, 0xb1, 0, ^uintptr(0))
	U("SendMessageW", e, 0x301, 0, 0)                       // WM_COPY
	U("SendMessageW", e, 0x437, 0, P(unsafe.Pointer(&sel))) // EM_EXSETSEL
	U("SetFocus", e)
}
func togglePin() {
	cfg.Pinned = !cfg.Pinned
	z := ^uintptr(0)
	if !cfg.Pinned {
		z = ^uintptr(1)
	}
	U("SetWindowPos", h, z, 0, 0, 0, 0, 3|0x10)
	U("InvalidateRect", pinButton, 0, 1)
	if err := saveConfig(); err != nil {
		alert(h, "Your settings couldn't be saved.", 0x30)
	}
	U("SetFocus", e)
}

// Rich Edit plain-text mode uses one font and Unicode bidirectional layout.
type charFormat struct {
	Size, Mask, Effects uint32
	Height, Offset      int32
	Color               uint32
	Charset, Pitch      byte
	Face                [32]uint16
}
type bidiOptions struct {
	Size          uint32
	Mask, Effects uint16
}

func apply() {
	cf := charFormat{Mask: 0x80000000 | 0x40000000 | 0x20000000 | 0x08000000, Height: int32(size * 15), Color: uint32(ink), Charset: 1}
	cf.Size = uint32(unsafe.Sizeof(cf))
	copy(cf.Face[:], syscall.StringToUTF16("Segoe UI"))
	U("SendMessageW", e, 0x444, 0, P(unsafe.Pointer(&cf))) // default format
	U("SendMessageW", e, 0x444, 4, P(unsafe.Pointer(&cf))) // all text
}
func key(v uintptr) bool { return U("GetKeyState", v)&0x8000 != 0 }
func editProc(a, m, w, l uintptr) uintptr {
	if m == 0x100 {
		if w == 27 {
			conceal()
			return 0
		}
		if key(0x11) && !key(0x12) {
			switch w {
			case 0x43:
				if key(0x10) {
					copyAll()
					return 0
				}
			case 0x54:
				if key(0x10) {
					togglePin()
					return 0
				}
			case 0x41: // Ctrl+A: select all, including multiline text.
				U("SendMessageW", e, 0xb1, 0, ^uintptr(0))
				return 0
			case 0xbc: // Ctrl+,
				openSettings()
				return 0
			case 0x4c:
				reset()
				return 0
			case 0x51:
				U("DestroyWindow", h)
				return 0
			case 0xbb, 0x6b, 0xbd, 0x6d:
				if w == 0xbb || w == 0x6b {
					size += 4
				} else {
					size -= 4
				}
				if size < 18 {
					size = 18
				}
				if size > 80 {
					size = 80
				}
				apply()
				cfg.Font = size
				if err := saveConfig(); err != nil {
					alert(h, "Your settings couldn't be saved.", 0x30)
				}
				return 0
			}
		}
	}
	// Suppress the control-character beep after handling custom commands.
	if m == 0x102 && (w == 27 || w == 1 || w == 12 || w == 17 || (key(0x10) && (w == 3 || w == 20))) {
		return 0
	}
	return U("CallWindowProcW", old, a, m, w, l)
}
func proc(a, m, w, l uintptr) uintptr {
	switch m {
	case 7:
		if e != 0 {
			U("SetFocus", e)
		}
		return 0
	case 0x133:
		G("SetTextColor", w, ink)
		G("SetBkColor", w, fieldColor)
		return fieldBrush
	case 0x14:
		return 1
	case 0xf:
		var ps paint
		dc := U("BeginPaint", a, P(unsafe.Pointer(&ps)))
		if dc != 0 {
			var r rc
			U("GetClientRect", a, P(unsafe.Pointer(&r)))
			U("FillRect", dc, P(unsafe.Pointer(&r)), edge)
			rounded(dc, rc{1, 1, r.R - 1, r.B - 1}, bg, px(22))
			// Inset writing surface, green brand marker, and quiet footer.
			rounded(dc, rc{int32(px(9)), int32(px(39)), r.R - int32(px(9)), r.B - int32(px(38))}, fieldBrush, px(12))
			rounded(dc, rc{int32(px(15)), int32(px(13)), int32(px(19)), int32(px(29))}, accentBrush, px(4))
			drawText(dc, appName, rc{int32(px(26)), int32(px(3)), r.R - int32(px(132)), int32(px(36))}, titleFont, accent, 0x24|0x8000)
			drawText(dc, countText, rc{int32(px(15)), r.B - int32(px(34)), r.R - int32(px(151)), r.B - int32(px(5))}, smallFont, muted, 0x24|0x8000)
		}
		U("EndPaint", a, P(unsafe.Pointer(&ps)))
		return 0
	case 0x2b: // WM_DRAWITEM
		return drawButton(l)
	case 0x111:
		if w&0xffff == 100 && w>>16&0xffff == 0x300 {
			updateCount()
			return 0
		}
		switch w & 0xffff {
		case idSettings:
			openSettings()
			return 0
		case idCopy:
			copyAll()
			return 0
		case idClear:
			reset()
			return 0
		case idPin:
			togglePin()
			return 0
		case idHide:
			conceal()
			return 0
		}
	case 0x84: // Empty header/footer space can be dragged.
		p := pt{int32(int16(l & 0xffff)), int32(int16((l >> 16) & 0xffff))}
		U("ScreenToClient", a, P(unsafe.Pointer(&p)))
		if p.Y < int32(px(38)) && p.X < int32(ww-px(128)) {
			return 2
		}
		if p.Y >= int32(hh-px(36)) && p.X < int32(ww-px(150)) {
			return 2
		}
		return 1
	case mouseCaptureMessage:
		if settingsWindow != 0 && shortcutEdit != 0 {
			setPending(w, l)
		}
		return 0
	case mouseToggleMessage:
		if !hot || !isMouseKey(activeVK) || settingsWindow != 0 || w != activeMod || l != activeVK {
			return 0
		}
		if U("IsWindowVisible", a) != 0 {
			conceal()
		} else {
			show()
		}
		return 0
	case 0x312:
		if w == activeID && hot && !isMouseKey(activeVK) {
			if settingsWindow != 0 {
				if shortcutEdit != 0 && U("GetFocus") == shortcutEdit {
					setPending(activeMod, activeVK)
					return 0
				}
				U("SetForegroundWindow", settingsWindow)
				return 0
			}
			if U("IsWindowVisible", a) != 0 {
				conceal()
			} else {
				show()
			}
		}
		return 0
	case 0x10:
		U("DestroyWindow", a)
		return 0
	case 2:
		if hot && !isMouseKey(activeVK) {
			U("UnregisterHotKey", a, activeID)
		}
		if mouseHook != 0 {
			U("UnhookWindowsHookEx", mouseHook)
			mouseHook = 0
		}
		if uiFont != 0 {
			G("DeleteObject", uiFont)
		}
		U("PostQuitMessage", 0)
		return 0
	}
	return U("DefWindowProcW", a, m, w, l)
}
func main() {
	runtime.LockOSThread()
	U("SetProcessDPIAware")
	mutex, _, err := k.NewProc("CreateMutexW").Call(0, 0, S("Local\\QuickTalkPremiumV2"))
	if mutex != 0 {
		defer call(k, "CloseHandle", mutex)
		if err == syscall.Errno(183) {
			U("MessageBoxW", 0, S("QuickTalk is already running. Use your shortcut to show it."), S(appName), 0x40)
			return
		}
	}
	loadConfig()
	size = cfg.Font
	dc := U("GetDC", 0)
	if dc != 0 {
		d := G("GetDeviceCaps", dc, 88)
		if d >= 72 && d <= 384 {
			scale = int(d)
		}
		U("ReleaseDC", 0, dc)
	}
	bg = G("CreateSolidBrush", surface)
	edge = G("CreateSolidBrush", accent)
	fieldBrush = G("CreateSolidBrush", fieldColor)
	buttonBrush = G("CreateSolidBrush", buttonColor)
	accentBrush = G("CreateSolidBrush", accent)
	defer G("DeleteObject", fieldBrush)
	defer G("DeleteObject", buttonBrush)
	defer G("DeleteObject", accentBrush)
	defer G("DeleteObject", bg)
	defer G("DeleteObject", edge)
	inst := call(k, "GetModuleHandleW", 0)
	instance = inst
	uiFont = G("CreateFontW", neg(px(15)), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, S("Segoe UI"))
	titleFont = G("CreateFontW", neg(px(18)), 0, 0, 0, 700, 0, 0, 0, 1, 0, 0, 5, 0, S("Segoe UI"))
	smallFont = G("CreateFontW", neg(px(12)), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, S("Segoe UI"))
	defer G("DeleteObject", titleFont)
	defer G("DeleteObject", smallFont)
	name := S("QuickTalkPremiumV2Window")
	klass = wc{Style: 3, Proc: syscall.NewCallback(proc), Instance: inst, Cursor: U("LoadCursorW", 0, 32512), Bg: bg, Name: name}
	klass.Size = uint32(unsafe.Sizeof(klass))
	if U("RegisterClassExW", P(unsafe.Pointer(&klass))) == 0 {
		return
	}
	var work rc
	U("SystemParametersInfoW", 0x30, 0, P(unsafe.Pointer(&work)), 0)
	sw, sh := int(work.R-work.L), int(work.B-work.T)
	if sw <= 0 || sh <= 0 {
		sw = int(U("GetSystemMetrics", 0))
		sh = int(U("GetSystemMetrics", 1))
	}
	ww, hh = windowSize(sw, sh)
	h = U("CreateWindowExW", 0x8|0x80, name, S(appName), 0x80000000|0x02000000, uintptr(int(work.L)+(sw-ww)/2), uintptr(int(work.T)+(sh-hh)/2), uintptr(ww), uintptr(hh), 0, 0, inst, 0)
	if h == 0 {
		return
	}
	reg := G("CreateRoundRectRgn", 0, 0, uintptr(ww+1), uintptr(hh+1), uintptr(px(24)), uintptr(px(24)))
	if reg != 0 {
		if U("SetWindowRgn", h, reg, 1) == 0 {
			G("DeleteObject", reg)
		}
	}
	// Load Windows' Unicode Rich Edit engine for mixed Arabic/English.
	rich, err := syscall.LoadDLL("Msftedit.dll")
	if err != nil {
		U("MessageBoxW", h, S("The Windows text editor component couldn't be loaded."), S(appName), 0x10)
		U("DestroyWindow", h)
		return
	}
	defer rich.Release()
	// Borderless plain-text editor with wrapping and automatic direction.
	pad := px(16)
	e = U("CreateWindowExW", 0, S("RICHEDIT50W"), S(""), 0x40000000|0x10000000|0x0004|0x0040|0x00010000, uintptr(pad), uintptr(px(44)), uintptr(ww-pad*2), uintptr(hh-px(86)), h, 100, inst, 0)
	if e == 0 {
		U("DestroyWindow", h)
		return
	}
	old = U("SetWindowLongPtrW", e, neg(4), syscall.NewCallback(editProc))
	if old == 0 {
		U("MessageBoxW", h, S("The text editor couldn't be started."), S(appName), 0x10)
		U("DestroyWindow", h)
		return
	}
	// EM_SETTEXTMODE: plain text, multi-level undo, multiple code pages.
	U("SendMessageW", e, 0x459, 1|8|32, 0)
	U("SendMessageW", e, 0x443, 0, fieldColor) // EM_SETBKGNDCOLOR
	// Determine reading direction and alignment from first strong character.
	bo := bidiOptions{Size: 8, Mask: 0x18, Effects: 0x18}
	U("SendMessageW", e, 0x4c8, 0, P(unsafe.Pointer(&bo)))
	// Disable automatic keyboard switching; respect the user's chosen layout.
	lang := U("SendMessageW", e, 0x479, 0, 0)
	U("SendMessageW", e, 0x478, 0, lang&^1)
	apply()
	U("SendMessageW", e, 0x435, 0, 100000) // EM_EXLIMITTEXT

	settingsButton = child(h, "BUTTON", "Settings", 0x10000|0xb, 0, 0, 72, 28, idSettings)
	hideButton = child(h, "BUTTON", "Hide", 0x10000|0xb, 0, 0, 48, 28, idHide)
	copyButton = child(h, "BUTTON", "Copy", 0x10000|0xb, 0, 0, 44, 26, idCopy)
	clearButton = child(h, "BUTTON", "Clear", 0x10000|0xb, 0, 0, 44, 26, idClear)
	pinButton = child(h, "BUTTON", "Pin", 0x10000|0xb, 0, 0, 44, 26, idPin)
	layoutMain()
	U("SendMessageW", e, 0x445, 0, 1) // EM_SETEVENTMASK: ENM_CHANGE
	updateCount()
	if !registerShortcut(cfg.Mod, cfg.VK) {
		if registerShortcut(0, 0x77) || registerShortcut(0, 0x78) {
			alert(h, "Your saved shortcut is unavailable. QuickTalk will use "+shortcutName(activeMod, activeVK)+" for now. You can change it in Settings.", 0x30)
		} else {
			alert(h, "No shortcut is available. The window will stay visible until you choose one in Settings.", 0x30)
		}
	}
	updateCount()
	if !cfg.StartHidden || !hot {
		show()
	}
	for {
		r := U("GetMessageW", P(unsafe.Pointer(&event)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if settingsWindow != 0 && event.H != shortcutEdit && event.M == 0x100 {
			if event.W == 27 {
				closeSettings()
				continue
			}
			if event.W == 13 && (event.H == widthEdit || event.H == heightEdit || event.H == fontEdit) {
				U("SendMessageW", settingsWindow, 0x111, 1, 0)
				continue
			}
		}
		if settingsWindow != 0 && !(event.H == shortcutEdit && (event.M == 0x100 || event.M == 0x101 || event.M == 0x104 || event.M == 0x105 || event.M == 0x102 || event.M == 0x106)) && U("IsDialogMessageW", settingsWindow, P(unsafe.Pointer(&event))) != 0 {
			continue
		}
		U("TranslateMessage", P(unsafe.Pointer(&event)))
		U("DispatchMessageW", P(unsafe.Pointer(&event)))
	}
}

// Settings use logical pixels (96 DPI) and Windows virtual-key codes.
type config struct {
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	FullWidth   bool    `json:"full_width"`
	Font        int     `json:"font_size"`
	Mod         uintptr `json:"modifiers"`
	VK          uintptr `json:"virtual_key"`
	Pinned      bool    `json:"always_on_top"`
	StartHidden bool    `json:"start_hidden"`
}

func defaults() config { return config{Width: 660, Height: 230, Font: 34, VK: 0x77, Pinned: true} }
func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "QuickTalk", "settings.json"), nil
}
func valid(c config) bool {
	if c.Width < 260 || c.Width > 2400 || c.Height < 120 || c.Height > 1600 || c.Font < 18 || c.Font > 80 || c.Mod&^15 != 0 {
		return false
	}
	return usableKey(c.VK)

}
func loadConfig() {
	path, err := configPath()
	if err != nil {
		return
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	v := defaults()
	if json.Unmarshal(b, &v) == nil && valid(v) {
		cfg = v
	}
}
func saveConfig() error {
	path, err := configPath()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0600)
}
func alert(owner uintptr, msg string, flags uintptr) {
	U("MessageBoxW", owner, S(msg), S(appName), flags)
}

// Windows global shortcuts use one main virtual key and optional modifiers.
func modifierKey(v uintptr) bool {
	switch v {
	case 0x10, 0x11, 0x12, 0x5b, 0x5c, 0xa0, 0xa1, 0xa2, 0xa3, 0xa4, 0xa5:
		return true
	}
	return false
}
func usableKey(v uintptr) bool {
	// Middle and side buttons are supported separately from RegisterHotKey.
	return isMouseKey(v) || v >= 8 && v <= 0xfe && v != 0x7b && v != 0xe5 && v != 0xe7 && !modifierKey(v)
}
func keyLabel(v uintptr) string {
	if v >= 0x70 && v <= 0x87 {
		return fmt.Sprintf("F%d", v-0x70+1)
	}
	if v >= 0x41 && v <= 0x5a || v >= 0x30 && v <= 0x39 {
		return string(rune(v))
	}
	if v >= 0x60 && v <= 0x69 {
		return fmt.Sprintf("Num %d", v-0x60)
	}
	names := map[uintptr]string{4: "Middle mouse", 5: "Mouse back", 6: "Mouse forward", 8: "Backspace", 9: "Tab", 13: "Enter", 19: "Pause", 20: "Caps Lock", 27: "Esc", 32: "Space", 33: "Page Up", 34: "Page Down", 35: "End", 36: "Home", 37: "Left", 38: "Up", 39: "Right", 40: "Down", 44: "Print Screen", 45: "Insert", 46: "Delete", 0x6a: "Num *", 0x6b: "Num +", 0x6d: "Num -", 0x6e: "Num .", 0x6f: "Num /", 0x90: "Num Lock", 0x91: "Scroll Lock"}
	if name, ok := names[v]; ok {
		return name
	}
	scan := U("MapVirtualKeyW", v, 4)
	if scan != 0 {
		l := (scan & 0xff) << 16
		if scan&0xff00 != 0 {
			l |= 1 << 24
		}
		var buf [128]uint16
		if U("GetKeyNameTextW", l, P(unsafe.Pointer(&buf[0])), uintptr(len(buf))) != 0 {
			return syscall.UTF16ToString(buf[:])
		}
	}
	return fmt.Sprintf("Key 0x%02X", v)
}
func shortcutName(mod, vk uintptr) string {
	s := ""
	if mod&2 != 0 {
		s += "Ctrl+"
	}
	if mod&1 != 0 {
		s += "Alt+"
	}
	if mod&4 != 0 {
		s += "Shift+"
	}
	if mod&8 != 0 {
		s += "Win+"
	}
	return s + keyLabel(vk)
}
func setPending(mod, vk uintptr) {
	pendingMod, pendingVK = mod, vk
	if shortcutEdit != 0 {
		U("SetWindowTextW", shortcutEdit, S(shortcutName(mod, vk)))
	}
}
func captureProc(a, m, w, l uintptr) uintptr {
	switch m {
	case 0x87: // WM_GETDLGCODE: keep keyboard input in this field.
		return 4 | 1 | 2 | 0x80
	case 0x100, 0x104: // WM_KEYDOWN / WM_SYSKEYDOWN
		if modifierKey(w) {
			return 0
		}
		if !usableKey(w) {
			return 0
		}
		var mod uintptr
		if key(0x11) {
			mod |= 2
		}
		if key(0x12) || (m == 0x104 && l&(1<<29) != 0) {
			mod |= 1
		}
		if key(0x10) {
			mod |= 4
		}
		if key(0x5b) || key(0x5c) {
			mod |= 8
		}
		setPending(mod, w)
		return 0
	case 0x101, 0x105, 0x102, 0x106, 0x103, 0x107:
		return 0
	}
	return U("CallWindowProcW", shortcutOld, a, m, w, l)
}

// WH_MOUSE_LL receives middle and X-button events globally. No mouse movements
// or unrelated clicks are recorded. Consume only a matching button press/release.
type mouseHookData struct {
	Pt                     pt
	MouseData, Flags, Time uint32
	ExtraInfo              uintptr
}

func isMouseKey(v uintptr) bool { return v == 4 || v == 5 || v == 6 }
func asyncModifiers() uintptr {
	var m uintptr
	if U("GetAsyncKeyState", 0x12)&0x8000 != 0 {
		m |= 1
	}
	if U("GetAsyncKeyState", 0x11)&0x8000 != 0 {
		m |= 2
	}
	if U("GetAsyncKeyState", 0x10)&0x8000 != 0 {
		m |= 4
	}
	if U("GetAsyncKeyState", 0x5b)&0x8000 != 0 || U("GetAsyncKeyState", 0x5c)&0x8000 != 0 {
		m |= 8
	}
	return m
}
func lowMouseProc(code, w, l uintptr) uintptr {
	if int32(code) == 0 && l != 0 {
		var vk uintptr
		down := false
		switch w {
		case 0x207, 0x208: // WM_MBUTTONDOWN / UP
			vk, down = 4, w == 0x207
		case 0x20b, 0x20c: // WM_XBUTTONDOWN / UP
			data := (*mouseHookData)(unsafe.Pointer(l))
			switch data.MouseData >> 16 {
			case 1:
				vk = 5
			case 2:
				vk = 6
			}
			down = w == 0x20b
		}
		if vk != 0 {
			if !down && swallowedMouse[vk] {
				swallowedMouse[vk] = false
				return 1
			}
			if down {
				if swallowedMouse[vk] {
					return 1
				}
				mod := asyncModifiers()
				if settingsWindow != 0 && shortcutEdit != 0 && U("GetForegroundWindow") == settingsWindow && U("GetFocus") == shortcutEdit {
					if U("PostMessageW", h, mouseCaptureMessage, mod, vk) != 0 {
						swallowedMouse[vk] = true
						return 1
					}
				} else if settingsWindow == 0 && hot && activeVK == vk && activeMod == mod {
					if U("PostMessageW", h, mouseToggleMessage, mod, vk) != 0 {
						swallowedMouse[vk] = true
						return 1
					}
				}
			}
		}
	}
	return U("CallNextHookEx", mouseHook, code, w, l)
}

var mouseCallback = syscall.NewCallback(lowMouseProc)

func ensureMouseHook() bool {
	if mouseHook == 0 {
		mouseHook = U("SetWindowsHookExW", 14, mouseCallback, instance, 0)
	}
	return mouseHook != 0
}
func registerShortcut(mod, vk uintptr) bool {
	if hot && mod == activeMod && vk == activeVK {
		return true
	}
	if isMouseKey(vk) {
		if !ensureMouseHook() {
			return false
		}
		if hot && !isMouseKey(activeVK) {
			U("UnregisterHotKey", h, activeID)
		}
		hot, activeMod, activeVK = true, mod, vk
		return true
	}
	id := uintptr(1)
	if hot && !isMouseKey(activeVK) && activeID == 1 {
		id = 2
	}
	if U("RegisterHotKey", h, id, mod|0x4000, vk) == 0 {
		return false
	}
	if hot && !isMouseKey(activeVK) {
		U("UnregisterHotKey", h, activeID)
	}
	hot, activeID, activeMod, activeVK = true, id, mod, vk
	return true
}
func child(parent uintptr, class, label string, style uintptr, x, y, w, ht int, id uintptr) uintptr {
	var exStyle uintptr
	if class == "STATIC" {
		style |= 0x2     // SS_RIGHT
		exStyle = 0x2000 // WS_EX_RTLREADING
	}
	v := U("CreateWindowExW", exStyle, S(class), S(label), 0x40000000|0x10000000|style, uintptr(px(x)), uintptr(px(y)), uintptr(px(w)), uintptr(px(ht)), parent, id, instance, 0)
	if v != 0 && uiFont != 0 {
		U("SendMessageW", v, 0x30, uiFont, 1)
	}
	return v
}
func putNumber(ctrl uintptr, n int) { U("SetWindowTextW", ctrl, S(strconv.Itoa(n))) }
func readNumber(ctrl uintptr) int {
	var buf [32]uint16
	U("GetWindowTextW", ctrl, P(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	n, _ := strconv.Atoi(syscall.UTF16ToString(buf[:]))
	return n
}
func fillSettings(c config) {
	putNumber(widthEdit, c.Width)
	putNumber(heightEdit, c.Height)
	putNumber(fontEdit, c.Font)
	setPending(c.Mod, c.VK)
	pendingHidden, pendingPin = c.StartHidden, c.Pinned
	U("InvalidateRect", startButton, 0, 1)
	U("InvalidateRect", settingsPin, 0, 1)
}

var startButton, settingsPin uintptr
var pendingHidden, pendingPin bool
var settingsClass wc
var settingsRegistered bool

func openSettings() {
	if settingsWindow != 0 {
		U("SetForegroundWindow", settingsWindow)
		return
	}
	if !settingsRegistered {
		settingsClass = wc{Style: 3, Proc: syscall.NewCallback(settingsProc), Instance: instance, Cursor: U("LoadCursorW", 0, 32512), Bg: bg, Name: S("QuickTalkV4Settings")}
		settingsClass.Size = uint32(unsafe.Sizeof(settingsClass))
		if U("RegisterClassExW", P(unsafe.Pointer(&settingsClass))) == 0 {
			alert(h, "تعذّر فتح الإعدادات.", 0x10)
			return
		}
		settingsRegistered = true
	}
	var bounds, work rc
	U("GetWindowRect", h, P(unsafe.Pointer(&bounds)))
	U("SystemParametersInfoW", 0x30, 0, P(unsafe.Pointer(&work)), 0)
	var r = rc{0, 0, int32(px(420)), int32(px(388))}
	style := uintptr(0x00c80000) // caption and system menu, no resize
	U("AdjustWindowRectEx", P(unsafe.Pointer(&r)), style, 0, 0x8|0x80|0x10000)
	w, ht := int(r.R-r.L), int(r.B-r.T)
	x, y := int(bounds.L)+(ww-w)/2, int(bounds.T)+(hh-ht)/2
	if x+w > int(work.R) {
		x = int(work.R) - w
	}
	if y+ht > int(work.B) {
		y = int(work.B) - ht
	}
	if x < int(work.L) {
		x = int(work.L)
	}
	if y < int(work.T) {
		y = int(work.T)
	}
	settingsWindow = U("CreateWindowExW", 0x8|0x80|0x10000, settingsClass.Name, S("إعدادات احكي"), style, uintptr(x), uintptr(y), uintptr(w), uintptr(ht), h, 0, instance, 0)
	if settingsWindow == 0 {
		alert(h, "تعذّر فتح الإعدادات.", 0x10)
		return
	}
	a := settingsWindow
	darkCaption(a)
	child(a, "STATIC", "النافذة والنص", 0, 20, 14, 380, 22, 0)
	child(a, "STATIC", "عرض النافذة (من 260 إلى 2400)", 0, 126, 47, 270, 23, 0)
	widthEdit = child(a, "EDIT", "", 0x800000|0x10000|0x2000|1, 20, 44, 96, 25, 201)
	child(a, "STATIC", "ارتفاع النافذة (من 120 إلى 1600)", 0, 126, 81, 270, 23, 0)
	heightEdit = child(a, "EDIT", "", 0x800000|0x10000|0x2000|1, 20, 78, 96, 25, 202)
	child(a, "STATIC", "حجم الخط (من 18 إلى 80)", 0, 126, 115, 270, 23, 0)
	fontEdit = child(a, "EDIT", "", 0x800000|0x10000|0x2000|1, 20, 112, 96, 25, 203)
	child(a, "STATIC", "اختصار إظهار وإخفاء النافذة", 0, 20, 157, 376, 22, 0)
	shortcutEdit = child(a, "EDIT", "", 0x800000|0x10000|0x800|0x80|1, 20, 183, 376, 32, 204)
	if shortcutEdit == 0 {
		closeSettings()
		alert(h, "تعذّر إنشاء خانة الاختصار.", 0x10)
		return
	}
	shortcutOld = U("SetWindowLongPtrW", shortcutEdit, neg(4), syscall.NewCallback(captureProc))
	if shortcutOld == 0 {
		closeSettings()
		alert(h, "تعذّر بدء تسجيل الاختصار.", 0x10)
		return
	}
	hint := "اضغط على الخانة ثم زر من الكيبورد أو الماوس (3/4/5).\r\nبتقدر تضيف Ctrl أو Alt أو Shift أو Win. اضغط حفظ."
	if !ensureMouseHook() {
		hint = "تعذّر التقاط أزرار الماوس. اختصارات الكيبورد شغالة."
	}
	child(a, "STATIC", hint, 0, 20, 222, 380, 48, 0)

	startButton = child(a, "BUTTON", "ابدأ مخفي", 0x10000|0xb, 226, 275, 170, 30, 210)
	settingsPin = child(a, "BUTTON", "التثبيت فوق البرامج", 0x10000|0xb, 20, 275, 190, 30, 211)
	child(a, "STATIC", "نسخ: Ctrl+Shift+C  |  مسح: Ctrl+L  |  خروج: Ctrl+Q", 0, 20, 310, 380, 23, 0)
	child(a, "BUTTON", "الافتراضي", 0x10000|0xb, 301, 338, 95, 32, 209)
	child(a, "BUTTON", "خروج", 0x10000|0xb, 235, 338, 58, 32, 212)
	child(a, "BUTTON", "إلغاء", 0x10000|0xb, 131, 338, 95, 32, 2)
	child(a, "BUTTON", "حفظ", 0x10000|0xb, 20, 338, 95, 32, 1)
	v := cfg
	if hot {
		v.Mod = activeMod
		v.VK = activeVK
	}
	fillSettings(v)
	U("EnableWindow", h, 0)
	U("ShowWindow", a, 5)
	U("SetForegroundWindow", a)
	U("SetFocus", widthEdit)
}
func closeSettings() {
	if settingsWindow == 0 {
		return
	}
	a := settingsWindow
	settingsWindow = 0
	U("EnableWindow", h, 1)
	U("DestroyWindow", a)
	shortcutEdit = 0
	shortcutOld = 0
	startButton, settingsPin = 0, 0
	show()
}
func settingsProc(a, m, w, l uintptr) uintptr {
	switch m {
	case 0x2b:
		return drawButton(l)
	case 0x133: // edit fields
		G("SetTextColor", w, ink)
		G("SetBkColor", w, fieldColor)
		return fieldBrush
	case 0x138: // static labels and readonly shortcut field
		if l == shortcutEdit {
			G("SetTextColor", w, ink)
			G("SetBkColor", w, fieldColor)
			return fieldBrush
		}
		G("SetTextColor", w, muted)
		G("SetBkColor", w, surface)
		return bg
	case 0x14:
		var r rc
		U("GetClientRect", a, P(unsafe.Pointer(&r)))
		U("FillRect", w, P(unsafe.Pointer(&r)), bg)
		return 1

	case 0x10:
		closeSettings()
		return 0
	case 0x111:
		switch w & 0xffff {
		case 1:
			c := config{Width: readNumber(widthEdit), Height: readNumber(heightEdit), Font: readNumber(fontEdit)}
			c.Mod, c.VK = pendingMod, pendingVK
			c.Pinned, c.StartHidden = pendingPin, pendingHidden
			if !valid(c) {
				alert(a, "تأكد من الأحجام المحددة واختار اختصار مدعوم.", 0x30)
				return 0
			}
			if c.Mod == 0 && (c.VK < 0x70 || c.VK > 0x87) && (!hot || c.VK != activeVK || activeMod != 0) {
				if U("MessageBoxW", a, S("هذا الاختصار ممكن يغيّر وظيفة الزر ببرامج ثانية. بدك تستخدمه؟"), S("احكي"), 0x34|0x100|0x180000) != 6 {
					return 0
				}
			}

			if !registerShortcut(c.Mod, c.VK) {
				alert(a, "هذا الاختصار غير متاح أو محجوز لويندوز. اختار اختصار ثاني. الاختصار الحالي ما تغيّر.", 0x30)
				return 0
			}
			cfg = c
			size = c.Font
			apply()
			resizeMain()
			if err := saveConfig(); err != nil {
				alert(a, "تم تطبيق الإعدادات، لكن تعذّر حفظها.", 0x30)
			}
			closeSettings()
			return 0
		case 2:
			closeSettings()
			return 0
		case 212:
			closeSettings()
			U("DestroyWindow", h)
			return 0
		case 210:
			pendingHidden = !pendingHidden
			U("InvalidateRect", startButton, 0, 1)
			return 0
		case 211:
			pendingPin = !pendingPin
			U("InvalidateRect", settingsPin, 0, 1)
			return 0
		case 209:
			fillSettings(defaults())
			return 0
		}
	}
	return U("DefWindowProcW", a, m, w, l)
}
// windowSize fits the configured size to the available screen area.
func windowSize(availableW, availableH int) (int, int) {
	w, ht := px(cfg.Width), px(cfg.Height)
	if max := availableW - px(30); max > 0 && w > max {
		w = max
	}
	if max := availableH - px(30); max > 0 && ht > max {
		ht = max
	}
	if cfg.FullWidth && availableW > 0 {
		w = availableW
	}
	return w, ht
}
func resizeMain() {
	var r, work rc
	U("GetWindowRect", h, P(unsafe.Pointer(&r)))
	U("SystemParametersInfoW", 0x30, 0, P(unsafe.Pointer(&work)), 0)
	ww, hh = windowSize(int(work.R-work.L), int(work.B-work.T))
	// Keep the window centered on the same point when its width changes.
	x, y := (int(r.L)+int(r.R)-ww)/2, int(r.T)
	if x+ww > int(work.R) {
		x = int(work.R) - ww
	}
	if y+hh > int(work.B) {
		y = int(work.B) - hh
	}
	if x < int(work.L) {
		x = int(work.L)
	}
	if y < int(work.T) {
		y = int(work.T)
	}
	U("SetWindowPos", h, 0, uintptr(x), uintptr(y), uintptr(ww), uintptr(hh), 0x14)
	reg := G("CreateRoundRectRgn", 0, 0, uintptr(ww+1), uintptr(hh+1), uintptr(px(24)), uintptr(px(24)))
	if reg != 0 && U("SetWindowRgn", h, reg, 1) == 0 {
		G("DeleteObject", reg)
	}
	layoutMain()
	updateCount()
	U("InvalidateRect", h, 0, 1)
}
func layoutMain() {
	pad := px(16)
	U("MoveWindow", e, uintptr(pad), uintptr(px(44)), uintptr(ww-pad*2), uintptr(hh-px(86)), 1)
	move := func(c uintptr, x, y, w, ht int) {
		U("MoveWindow", c, uintptr(x), uintptr(y), uintptr(w), uintptr(ht), 1)
	}
	move(settingsButton, ww-px(126), px(6), px(72), px(28))
	move(hideButton, ww-px(50), px(6), px(42), px(28))
	move(copyButton, ww-px(146), hh-px(32), px(44), px(25))
	move(clearButton, ww-px(100), hh-px(32), px(44), px(25))
	move(pinButton, ww-px(54), hh-px(32), px(44), px(25))
}
func rounded(dc uintptr, r rc, brush uintptr, radius int) {
	oldBrush := G("SelectObject", dc, brush)
	oldPen := G("SelectObject", dc, G("GetStockObject", 8)) // NULL_PEN
	G("RoundRect", dc, uintptr(r.L), uintptr(r.T), uintptr(r.R), uintptr(r.B), uintptr(radius), uintptr(radius))
	G("SelectObject", dc, oldPen)
	G("SelectObject", dc, oldBrush)
}
func drawText(dc uintptr, text string, r rc, font, color, flags uintptr) {
	f := G("SelectObject", dc, font)
	G("SetBkMode", dc, 1)
	G("SetTextColor", dc, color)
	b := syscall.StringToUTF16(text)
	U("DrawTextW", dc, P(unsafe.Pointer(&b[0])), uintptr(len(b)-1), P(unsafe.Pointer(&r)), flags|0x800)
	G("SelectObject", dc, f)
}

type drawItem struct {
	Type, ID, Item, Action, State uint32
	Window, DC                    uintptr
	Rect                          rc
	Data                          uintptr
}

func drawButton(l uintptr) uintptr {
	if l == 0 {
		return 0
	}
	d := (*drawItem)(unsafe.Pointer(l))
	if d.Type != 4 {
		return 0
	} // ODT_BUTTON
	var b [128]uint16
	U("GetWindowTextW", d.Window, P(unsafe.Pointer(&b[0])), uintptr(len(b)))
	label := syscall.UTF16ToString(b[:])
	selected := d.ID == 1 || d.ID == idPin && cfg.Pinned || d.ID == 210 && pendingHidden || d.ID == 211 && pendingPin
	if d.ID == 210 {
		if pendingHidden {
			label = "ابدأ مخفي: نعم"
		} else {
			label = "ابدأ مخفي: لا"
		}
	}
	if d.ID == 211 {
		if pendingPin {
			label = "التثبيت: مفعّل"
		} else {
			label = "التثبيت: متوقف"
		}
	}
	U("FillRect", d.DC, P(unsafe.Pointer(&d.Rect)), bg)
	brush, color := buttonBrush, uintptr(ink)
	if selected {
		brush, color = accentBrush, fieldColor
	}
	if d.State&1 != 0 {
		brush, color = edge, fieldColor
	}
	rounded(d.DC, d.Rect, brush, px(8))
	f := uiFont
	if d.ID >= 101 && d.ID <= 105 {
		f = smallFont
	}
	drawText(d.DC, label, d.Rect, f, color, 0x20025)
	if d.State&0x10 != 0 {
		r := d.Rect
		r.L += 3
		r.T += 3
		r.R -= 3
		r.B -= 3
		U("DrawFocusRect", d.DC, P(unsafe.Pointer(&r)))
	}
	return 1
}
func darkCaption(a uintptr) {
	dll := syscall.NewLazyDLL("dwmapi.dll")
	proc := dll.NewProc("DwmSetWindowAttribute")
	if proc.Find() == nil {
		var yes uint32 = 1
		if result, _, _ := proc.Call(a, 20, P(unsafe.Pointer(&yes)), 4); result != 0 {
			proc.Call(a, 19, P(unsafe.Pointer(&yes)), 4)
		}
	}
}
