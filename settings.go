package main

import (
	"fmt"
	"math"
	"strconv"
	"syscall"
	"unsafe"
)

// Settings palette (COLORREF, 0xBBGGRR). A softer green than the overlay's
// border keeps the form easy on the eyes.
const (
	softAccent  = 0x8fd87b // RGB #7BD88F
	cardColor   = 0x241f1d // RGB #1D1F24
	pageColor   = 0x1a1615 // RGB #15161A
	inputColor  = 0x161312 // RGB #121316
	hoverColor  = 0x39322e // RGB #2E3239
	borderColor = 0x4b433d // RGB #3D434B
	softInk     = 0xf0ecea // RGB #EAECF0
	softMuted   = 0xb0a69e // RGB #9EA6B0
)

const (
	idSave       = 1
	idCancel     = 2
	idFont       = 203
	idShortcut   = 204
	idReset      = 209
	idHidden     = 210
	idTop        = 211
	idQuit       = 212
	idStepper    = 220 // decrease; the next ID increases
	idSize       = 230 // one ID per size preset
	idCardLabel  = 300
	idCardHint   = 301
	idPageHeader = 302
)

const (
	settingsW = 460
	settingsH = 548
)

// box is a rectangle in logical (96 DPI) pixels.
type box struct{ X, Y, W, H int }

func (b box) rect() rc {
	return rc{int32(px(b.X)), int32(px(b.Y)), int32(px(b.X + b.W)), int32(px(b.Y + b.H))}
}

// sizePreset is a ready-made window size. Full width follows the screen.
type sizePreset struct {
	label         string
	width, height int
	full          bool
	icon          box // miniature of the window; only W and H are used
}

var sizePresets = [4]sizePreset{
	{"Default", 660, 230, false, box{W: 28, H: 12}},
	{"Medium", 860, 280, false, box{W: 38, H: 17}},
	{"Large", 1100, 360, false, box{W: 48, H: 23}},
	{"Full width", 660, 230, true, box{W: 72, H: 12}},
}

const fontMin, fontMax, fontStep = 18, 80, 2

var (
	cards       = []box{{20, 43, 420, 174}, {20, 261, 420, 76}, {20, 381, 420, 108}}
	fontBox     = box{292, 173, 132, 34}
	shortcutBox = box{264, 279, 160, 40}

	startButton, settingsPin          uintptr
	sizeButtons                       [4]uintptr
	sizeLabel                         uintptr
	pendingWidth, pendingHeight       int
	pendingFull                       bool
	pendingHidden, pendingPin         bool
	settingsClass                     wc
	settingsRegistered                bool
	pageBrush, cardBrush, inputBrush  uintptr
	labelFont, hintFont, settingsBold uintptr
)

func putNumber(ctrl uintptr, n int) { U("SetWindowTextW", ctrl, S(strconv.Itoa(n))) }
func readNumber(ctrl uintptr) int {
	var buf [32]uint16
	U("GetWindowTextW", ctrl, P(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	n, _ := strconv.Atoi(syscall.UTF16ToString(buf[:]))
	return n
}
func nudgeFont(direction int) {
	n := readNumber(fontEdit) + direction*fontStep
	if n < fontMin {
		n = fontMin
	}
	if n > fontMax {
		n = fontMax
	}
	putNumber(fontEdit, n)
}
func (p sizePreset) selected() bool {
	if p.full || pendingFull {
		return p.full && pendingFull
	}
	return p.width == pendingWidth && p.height == pendingHeight
}

// setSize selects a size. A size from an older settings file may match no
// preset; it stays in use, and is named here, until a preset is chosen.
func setSize(width, height int, full bool) {
	pendingWidth, pendingHeight, pendingFull = width, height, full
	label := fmt.Sprintf("Size: custom (%d × %d)", width, height)
	for i, p := range sizePresets {
		if p.selected() {
			label = "Size"
		}
		U("InvalidateRect", sizeButtons[i], 0, 0)
	}
	U("SetWindowTextW", sizeLabel, S(label))
}
func fillSettings(c config) {
	setSize(c.Width, c.Height, c.FullWidth)
	putNumber(fontEdit, c.Font)
	setPending(c.Mod, c.VK)
	pendingHidden, pendingPin = c.StartHidden, c.Pinned
	U("InvalidateRect", startButton, 0, 0)
	U("InvalidateRect", settingsPin, 0, 0)
}

func initSettingsClass() bool {
	if settingsRegistered {
		return true
	}
	pageBrush = G("CreateSolidBrush", pageColor)
	cardBrush = G("CreateSolidBrush", cardColor)
	inputBrush = G("CreateSolidBrush", inputColor)
	font := func(size int, weight uintptr) uintptr {
		return G("CreateFontW", neg(px(size)), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, S("Segoe UI"))
	}
	labelFont, hintFont, settingsBold = font(15, 400), font(12, 400), font(13, 600)
	settingsClass = wc{Style: 3, Proc: syscall.NewCallback(settingsProc), Instance: instance, Cursor: U("LoadCursorW", 0, 32512), Bg: pageBrush, Name: S("QuickTalkV4Settings")}
	settingsClass.Size = uint32(unsafe.Sizeof(settingsClass))
	settingsRegistered = U("RegisterClassExW", P(unsafe.Pointer(&settingsClass))) != 0
	return settingsRegistered
}

func openSettings() {
	if settingsWindow != 0 {
		U("SetForegroundWindow", settingsWindow)
		return
	}
	if !initSettingsClass() {
		alert(h, "Settings couldn't be opened.", 0x10)
		return
	}
	var bounds, work rc
	U("GetWindowRect", h, P(unsafe.Pointer(&bounds)))
	U("SystemParametersInfoW", 0x30, 0, P(unsafe.Pointer(&work)), 0)
	r := box{0, 0, settingsW, settingsH}.rect()
	const style, exStyle = 0x02c80000, 0x8 | 0x1 | 0x10000 // caption, system menu, clip children
	U("AdjustWindowRectEx", P(unsafe.Pointer(&r)), style, 0, exStyle)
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
	settingsWindow = U("CreateWindowExW", exStyle, settingsClass.Name, S("QuickTalk Settings"), style, uintptr(x), uintptr(y), uintptr(w), uintptr(ht), h, 0, instance, 0)
	if settingsWindow == 0 {
		alert(h, "Settings couldn't be opened.", 0x10)
		return
	}
	a := settingsWindow
	darkCaption(a)
	text := func(s string, x, y, w, ht int, id, font uintptr) uintptr {
		v := child(a, "STATIC", s, 0, x, y, w, ht, id)
		U("SendMessageW", v, 0x30, font, 0)
		return v
	}
	button := func(s string, b box, id uintptr) uintptr {
		return child(a, "BUTTON", s, 0x10000|0xb, b.X, b.Y, b.W, b.H, id)
	}

	text("Window", 22, 16, 300, 20, idPageHeader, settingsBold)
	sizeLabel = text("Size", 36, 52, 380, 21, idCardLabel, labelFont)
	for i, p := range sizePresets {
		sizeButtons[i] = button(p.label, box{36 + i*99, 80, 91, 72}, uintptr(idSize+i))
	}
	text("Text size", 36, 170, 240, 21, idCardLabel, labelFont)
	text(fmt.Sprintf("%d to %d", fontMin, fontMax), 36, 191, 240, 18, idCardHint, hintFont)
	button("−", box{fontBox.X + 2, fontBox.Y + 2, 32, 30}, idStepper)
	fontEdit = child(a, "EDIT", "", 0x10000|0x2000|1, fontBox.X+36, fontBox.Y+7, 60, 20, idFont)
	U("SendMessageW", fontEdit, 0x30, labelFont, 0)
	U("SendMessageW", fontEdit, 0xc5, 2, 0) // EM_LIMITTEXT
	button("+", box{fontBox.X + 98, fontBox.Y + 2, 32, 30}, idStepper+1)

	hint := "Click the box, then press a key\r\nor a middle or side mouse button."
	if !ensureMouseHook() {
		hint = "Click the box, then press a key.\r\nMouse buttons aren't available."
	}
	text("Shortcut", 22, 234, 300, 20, idPageHeader, settingsBold)
	text("Show or hide QuickTalk", 36, 269, 220, 21, idCardLabel, labelFont)
	text(hint, 36, 292, 220, 36, idCardHint, hintFont)
	shortcutEdit = child(a, "EDIT", "", 0x10000|0x800|0x80|1, shortcutBox.X+8, shortcutBox.Y+10, shortcutBox.W-16, 20, idShortcut)
	if shortcutEdit != 0 {
		U("SendMessageW", shortcutEdit, 0x30, labelFont, 0)
		shortcutOld = U("SetWindowLongPtrW", shortcutEdit, neg(4), syscall.NewCallback(captureProc))
	}
	if shortcutOld == 0 {
		closeSettings()
		alert(h, "The shortcut field couldn't be created.", 0x10)
		return
	}

	text("Behavior", 22, 354, 300, 20, idPageHeader, settingsBold)
	settingsPin = button("Keep on top", box{24, 383, 412, 51}, idTop)
	startButton = button("Start hidden", box{24, 436, 412, 51}, idHidden)

	button("Reset to defaults", box{20, 500, 122, 34}, idReset)
	button("Quit app", box{146, 500, 72, 34}, idQuit)
	button("Cancel", box{258, 500, 86, 34}, idCancel)
	button("Save", box{354, 500, 86, 34}, idSave)

	v := cfg
	if hot {
		v.Mod, v.VK = activeMod, activeVK
	}
	fillSettings(v)
	U("EnableWindow", h, 0)
	U("ShowWindow", a, 5)
	U("SetForegroundWindow", a)
	U("SetFocus", fontEdit)
}

func closeSettings() {
	if settingsWindow == 0 {
		return
	}
	a := settingsWindow
	settingsWindow = 0
	U("EnableWindow", h, 1)
	U("DestroyWindow", a)
	shortcutEdit, shortcutOld = 0, 0
	fontEdit, sizeLabel, startButton, settingsPin = 0, 0, 0, 0
	sizeButtons = [4]uintptr{}
	show()
}

// settingsKey handles keys that IsDialogMessage would treat differently.
func settingsKey(target, vk uintptr) bool {
	if target == shortcutEdit {
		return false
	}
	switch vk {
	case 27: // Esc
		closeSettings()
		return true
	case 13: // Enter activates the focused button; in the text size field it saves.
		id := U("GetDlgCtrlID", target)
		if id == idFont {
			id = idSave
		}
		U("SendMessageW", settingsWindow, 0x111, id, 0)
		return true
	case 0x26, 0x28: // Up and Down adjust the text size.
		if target == fontEdit {
			if vk == 0x26 {
				nudgeFont(1)
			} else {
				nudgeFont(-1)
			}
			return true
		}
	}
	return false
}

func saveSettings(a uintptr) {
	font := readNumber(fontEdit)
	if font < fontMin || font > fontMax {
		alert(a, fmt.Sprintf("Text size must be between %d and %d.", fontMin, fontMax), 0x30)
		U("SetFocus", fontEdit)
		U("SendMessageW", fontEdit, 0xb1, 0, ^uintptr(0))
		return
	}
	c := config{Width: pendingWidth, Height: pendingHeight, FullWidth: pendingFull, Font: font,
		Mod: pendingMod, VK: pendingVK, Pinned: pendingPin, StartHidden: pendingHidden}
	if !valid(c) {
		alert(a, "That shortcut isn't supported. Choose another one.", 0x30)
		return
	}
	if c.Mod == 0 && (c.VK < 0x70 || c.VK > 0x87) && (!hot || c.VK != activeVK || activeMod != 0) {
		if U("MessageBoxW", a, S("This shortcut may stop the key or button from working in other apps. Use it anyway?"), S(appName), 0x34|0x100) != 6 {
			return
		}
	}
	if !registerShortcut(c.Mod, c.VK) {
		alert(a, "That shortcut is unavailable or reserved by Windows. Choose another one. Your current shortcut hasn't changed.", 0x30)
		return
	}
	cfg = c
	size = c.Font
	apply()
	resizeMain()
	U("InvalidateRect", pinButton, 0, 1)
	if err := saveConfig(); err != nil {
		alert(a, "Your settings were applied but couldn't be saved.", 0x30)
	}
	closeSettings()
}

func settingsProc(a, m, w, l uintptr) uintptr {
	switch m {
	case 0x2b: // WM_DRAWITEM
		return drawSettingsButton(l)
	case 0x133, 0x138: // WM_CTLCOLOREDIT / WM_CTLCOLORSTATIC
		color, back, brush := uintptr(softInk), uintptr(cardColor), cardBrush
		switch U("GetDlgCtrlID", l) {
		case idFont, idShortcut:
			back, brush = inputColor, inputBrush
		case idCardHint:
			color = softMuted
		case idPageHeader:
			color, back, brush = softMuted, pageColor, pageBrush
		}
		G("SetTextColor", w, color)
		G("SetBkColor", w, back)
		return brush
	case 0x14: // WM_ERASEBKGND
		return 1
	case 0xf: // WM_PAINT
		var ps paint
		dc := U("BeginPaint", a, P(unsafe.Pointer(&ps)))
		if dc != 0 {
			paintSettings(a, dc)
		}
		U("EndPaint", a, P(unsafe.Pointer(&ps)))
		return 0
	case 0x201: // WM_LBUTTONDOWN: the whole input box is clickable.
		p := pt{int32(int16(l & 0xffff)), int32(int16((l >> 16) & 0xffff))}
		if inside(p, shortcutBox) {
			U("SetFocus", shortcutEdit)
		}
		if inside(p, fontBox) {
			U("SetFocus", fontEdit)
		}
		return 0
	case 0x10: // WM_CLOSE
		closeSettings()
		return 0
	case 0x111: // WM_COMMAND
		id, code := int(w&0xffff), w>>16&0xffff
		if id == idFont || id == idShortcut {
			if code == 0x100 || code == 0x200 { // focus ring
				b := shortcutBox
				if id == idFont {
					b = fontBox
				}
				r := b.rect()
				U("InvalidateRect", a, P(unsafe.Pointer(&r)), 0)
			}
			return 0
		}
		if id >= idSize && id < idSize+len(sizePresets) {
			p := sizePresets[id-idSize]
			setSize(p.width, p.height, p.full)
			return 0
		}
		switch id {
		case idSave:
			saveSettings(a)
		case idCancel:
			closeSettings()
		case idQuit:
			closeSettings()
			U("DestroyWindow", h)
		case idHidden:
			pendingHidden = !pendingHidden
			U("InvalidateRect", startButton, 0, 0)
		case idTop:
			pendingPin = !pendingPin
			U("InvalidateRect", settingsPin, 0, 0)
		case idStepper:
			nudgeFont(-1)
		case idStepper + 1:
			nudgeFont(1)
		case idReset:
			fillSettings(defaults())
		}
		return 0
	}
	return U("DefWindowProcW", a, m, w, l)
}

func inside(p pt, b box) bool {
	r := b.rect()
	return p.X >= r.L && p.X < r.R && p.Y >= r.T && p.Y < r.B
}

func paintSettings(a, dc uintptr) {
	var r rc
	U("GetClientRect", a, P(unsafe.Pointer(&r)))
	U("FillRect", dc, P(unsafe.Pointer(&r)), pageBrush)
	for _, c := range cards {
		smoothRect(dc, c.rect(), px(10), cardColor, cardColor)
	}
	line := func(y int) {
		d := rc{int32(px(36)), int32(px(y)), int32(px(424)), int32(px(y) + 1)}
		U("FillRect", dc, P(unsafe.Pointer(&d)), pageBrush)
	}
	line(162)
	line(435)
	focus := U("GetFocus")
	input := func(b box, edit uintptr) {
		border := uintptr(borderColor)
		if edit != 0 && focus == edit {
			border = softAccent
		}
		smoothRect(dc, b.rect(), px(7), inputColor, border)
	}
	input(fontBox, fontEdit)
	input(shortcutBox, shortcutEdit)
}

func drawSettingsButton(l uintptr) uintptr {
	if l == 0 {
		return 0
	}
	d := (*drawItem)(unsafe.Pointer(l))
	if d.Type != 4 { // ODT_BUTTON
		return 0
	}
	var b [64]uint16
	U("GetWindowTextW", d.Window, P(unsafe.Pointer(&b[0])), uintptr(len(b)))
	label := syscall.UTF16ToString(b[:])
	pressed, focused := d.State&1 != 0, d.State&0x10 != 0
	r := d.Rect

	switch {
	case d.ID == idTop || d.ID == idHidden:
		on, hint := pendingPin, "Stay above other windows"
		if d.ID == idHidden {
			on, hint = pendingHidden, "Wait in the background until you use the shortcut"
		}
		U("FillRect", d.DC, P(unsafe.Pointer(&r)), cardBrush)
		if focused {
			smoothRect(d.DC, r, px(8), cardColor, softAccent)
		}
		left, right := r.L+int32(px(12)), r.R-int32(px(12))
		drawText(d.DC, label, rc{left, int32(px(5)), right - int32(px(56)), int32(px(27))}, labelFont, softInk, 0x24)
		drawText(d.DC, hint, rc{left, int32(px(26)), right - int32(px(56)), int32(px(45))}, hintFont, softMuted, 0x24)
		drawToggle(d.DC, right-int32(px(42)), (r.B-int32(px(24)))/2, on)
	case d.ID >= idSize && d.ID < idSize+uint32(len(sizePresets)):
		p := sizePresets[d.ID-idSize]
		fill, border, icon, color := uintptr(inputColor), uintptr(borderColor), uintptr(borderColor), uintptr(softMuted)
		if p.selected() {
			fill, border, icon, color = hoverColor, softAccent, softAccent, softInk
		}
		if pressed {
			fill = hoverColor
		}
		if focused {
			border = softInk
		}
		U("FillRect", d.DC, P(unsafe.Pointer(&r)), cardBrush)
		smoothRect(d.DC, r, px(8), fill, border)
		w, ht := int32(px(p.icon.W)), int32(px(p.icon.H))
		x, y := (r.R-w)/2, int32(px(25))-ht/2
		smoothRect(d.DC, rc{x, y, x + w, y + ht}, px(3), icon, icon)
		drawText(d.DC, label, rc{0, int32(px(44)), r.R, int32(px(66))}, hintFont, color, 0x25)
	case d.ID == idStepper || d.ID == idStepper+1:
		U("FillRect", d.DC, P(unsafe.Pointer(&r)), inputBrush)
		fill, border := uintptr(inputColor), uintptr(inputColor)
		if pressed {
			fill, border = hoverColor, hoverColor
		}
		if focused {
			border = softAccent
		}
		smoothRect(d.DC, r, px(6), fill, border)
		drawText(d.DC, label, r, labelFont, softInk, 0x25)
	default:
		U("FillRect", d.DC, P(unsafe.Pointer(&r)), pageBrush)
		fill, color, font := uintptr(hoverColor), uintptr(softInk), labelFont
		switch d.ID {
		case idSave:
			fill, color = softAccent, pageColor
		case idReset, idQuit:
			fill, color, font = pageColor, softMuted, hintFont
		}
		border := fill
		if pressed {
			fill = borderColor
			color = softInk
		}
		if focused {
			border = softAccent
			if d.ID == idSave {
				border = softInk
			}
		}
		smoothRect(d.DC, r, px(8), fill, border)
		drawText(d.DC, label, r, font, color, 0x25)
	}
	return 1
}

func drawToggle(dc uintptr, x, y int32, on bool) {
	w, ht, gap := int32(px(42)), int32(px(24)), int32(px(4))
	track, knob, knobX := uintptr(borderColor), uintptr(softInk), x+gap
	if on {
		track, knob, knobX = softAccent, pageColor, x+w-ht+gap
	}
	smoothRect(dc, rc{x, y, x + w, y + ht}, int(ht)/2, track, track)
	d := ht - gap*2
	smoothRect(dc, rc{knobX, y + gap, knobX + d, y + gap + d}, int(d)/2, knob, knob)
}

// GDI+ draws the anti-aliased corners that plain GDI can't.
var gdip = syscall.NewLazyDLL("gdiplus.dll")
var gdipToken uintptr

func D(n string, a ...uintptr) uintptr { return call(gdip, n, a...) }

func startGDIPlus() bool {
	if gdipToken != 0 {
		return true
	}
	if gdip.Load() != nil {
		return false
	}
	input := struct {
		Version          uint32
		Callback         uintptr
		NoThread, NoCode int32
	}{Version: 1}
	return D("GdiplusStartup", P(unsafe.Pointer(&gdipToken)), P(unsafe.Pointer(&input)), 0) == 0
}

func argb(c uintptr) uintptr { return 0xff000000 | c&0xff<<16 | c&0xff00 | c>>16&0xff }

func smoothRect(dc uintptr, r rc, radius int, fill, border uintptr) {
	if !startGDIPlus() {
		brush := G("CreateSolidBrush", fill)
		rounded(dc, r, brush, radius*2)
		G("DeleteObject", brush)
		return
	}
	var canvas, path, brush, pen uintptr
	if D("GdipCreateFromHDC", dc, P(unsafe.Pointer(&canvas))) != 0 {
		return
	}
	defer D("GdipDeleteGraphics", canvas)
	D("GdipSetSmoothingMode", canvas, 4) // anti-alias
	D("GdipCreatePath", 0, P(unsafe.Pointer(&path)))
	defer D("GdipDeletePath", path)
	x, y, d := uintptr(r.L), uintptr(r.T), uintptr(radius*2)
	right, bottom := uintptr(r.R)-1-d, uintptr(r.B)-1-d
	arc := func(x, y uintptr, start float32) {
		D("GdipAddPathArcI", path, x, y, d, d, uintptr(math.Float32bits(start)), uintptr(math.Float32bits(90)))
	}
	arc(x, y, 180)
	arc(right, y, 270)
	arc(right, bottom, 0)
	arc(x, bottom, 90)
	D("GdipClosePathFigure", path)
	D("GdipCreateSolidFill", argb(fill), P(unsafe.Pointer(&brush)))
	D("GdipFillPath", canvas, brush, path)
	D("GdipDeleteBrush", brush)
	// A one-pixel pen is the default; width is a float in the second argument.
	D("GdipCreatePen1", argb(border), uintptr(math.Float32bits(1)), 2, P(unsafe.Pointer(&pen)))
	D("GdipDrawPath", canvas, pen, path)
	D("GdipDeletePen", pen)
}

func darkCaption(a uintptr) {
	proc := syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	if proc.Find() != nil {
		return
	}
	var yes uint32 = 1
	if result, _, _ := proc.Call(a, 20, P(unsafe.Pointer(&yes)), 4); result != 0 {
		proc.Call(a, 19, P(unsafe.Pointer(&yes)), 4)
	}
	// Windows 11 can match the title bar to the page; Windows 10 ignores this.
	var caption uint32 = pageColor
	proc.Call(a, 35, P(unsafe.Pointer(&caption)), 4)
}
