package main

import (
	"fmt"
	"github.com/scottjones-alice/Trash-Panda/internal/panda"
	"github.com/scottjones-alice/Trash-Panda/mobile/poses"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const (
	wmDestroy        = 2
	wmSettingChange  = 26
	wmDisplayChange  = 126
	wmTimer          = 275
	wmMoveMouse      = 512
	wmLeftDown       = 513
	wmLeftUp         = 514
	wmRightUp        = 517
	wmCaptureChanged = 533
	wmTray           = 0x8001
)

type app struct {
	atlas                                               poses.Atlas
	profile                                             panda.Profile
	path                                                string
	mind                                                *panda.Mind
	area                                                image.Rectangle
	window, taskbar                                     uintptr
	tray                                                trayData
	canvas                                              surface
	frame                                               int
	paused, hidden, focus, held, drag, menuOpen, failed bool
	origin, start                                       image.Point
}

func main() {
	runtime.LockOSThread()
	dir := os.Getenv("LOCALAPPDATA")
	if dir == "" {
		alert("Local application data folder unavailable.")
		return
	}
	if err := run(filepath.Join(dir, "TrashPanda", "profile.json")); err != nil {
		alert(err.Error())
	}
}
func run(path string) error {
	kernel.NewProc("SetLastError").Call(0)
	mutex, _, err := kernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(wide("Local\\TrashPanda.Desktop"))))
	if mutex == 0 {
		return err
	}
	defer kernel.NewProc("CloseHandle").Call(mutex)
	if err == syscall.ERROR_ALREADY_EXISTS {
		return fmt.Errorf("Already running. Open Trash Panda from the notification area.")
	}
	dpi := u("SetProcessDpiAwarenessContext")
	if dpi.Find() == nil {
		dpi.Call(^uintptr(3))
	}
	p, e := panda.Load(path)
	if e != nil {
		return fmt.Errorf("Check or restore %s before starting. %w", path, e)
	}
	a := &app{profile: p, path: path, mind: panda.New(uint64(time.Now().UnixNano()))}
	return a.loop()
}
func (a *app) loop() error {
	inst, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	name := wide("TrashPanda.Desktop")
	arrow, _, _ := u("LoadCursorW").Call(0, 32512)
	wc := windowClass{Proc: syscall.NewCallback(a.proc), Instance: inst, Name: name, Cursor: arrow}
	atom, _, err := u("RegisterClassW").Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		return err
	}
	defer u("UnregisterClassW").Call(atom, inst)
	if e := a.canvas.init(); e != nil {
		return e
	}
	defer a.canvas.close()
	a.recoverPosition()
	if e := a.profile.Save(a.path); e != nil {
		return e
	}
	// WS_EX_LAYERED | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE, WS_POPUP
	a.window, _, err = u("CreateWindowExW").Call(0x8080080, atom, uintptr(unsafe.Pointer(wide("Trash Panda"))), 0x80000000, 0, 0, size, size, 0, 0, inst, 0)
	if a.window == 0 {
		return err
	}
	defer u("DestroyWindow").Call(a.window)
	a.taskbar, _, _ = u("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	a.tray = trayData{Size: uint32(unsafe.Sizeof(a.tray)), Window: a.window, ID: 1, Flags: 7, Callback: wmTray, Icon: icon()}
	defer u("DestroyIcon").Call(a.tray.Icon)
	tip, _ := syscall.UTF16FromString("Trash Panda • " + a.profile.Friend.Name)
	copy(a.tray.Tip[:127], tip)
	if !a.addTray() {
		return fmt.Errorf("Windows notification area unavailable")
	}
	defer notify.Call(2, uintptr(unsafe.Pointer(&a.tray)))
	a.refresh()
	var msg message
	for {
		ok, _, e := u("GetMessageW").Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ok) < 0 {
			return e
		}
		if ok == 0 {
			return nil
		}
		u("TranslateMessage").Call(uintptr(unsafe.Pointer(&msg)))
		u("DispatchMessageW").Call(uintptr(unsafe.Pointer(&msg)))
	}
}
func (a *app) addTray() bool {
	ok, _, _ := notify.Call(0, uintptr(unsafe.Pointer(&a.tray)))
	return ok != 0
}
func (a *app) recoverPosition() {
	if a.mind.Moving() {
		a.mind.Rest()
		a.frame = 0
	}
	d := &a.profile.Local
	w := d.Pixels()
	if !d.Placed {
		a.area = workArea(cursor())
		d.Anchor = a.area.Max.Sub(image.Pt(w+48, w*3/4+12))
		d.Placed = true
	} else {
		a.area = workArea(d.Anchor.Add(image.Pt(w/2, w*3/8)))
	}
	d.Anchor = d.Fit(d.Anchor, a.area)
	a.mind.Offset = 0
}
func (a *app) save() {
	if e := a.profile.Save(a.path); e != nil {
		alert("Settings could not be saved. " + e.Error())
	}
}
func (a *app) position() image.Point { return a.profile.Local.Anchor.Add(image.Pt(a.mind.Offset, 0)) }
func (a *app) paint() {
	if a.failed {
		return
	}
	pos := a.position()
	index, phase := int(a.mind.Action), a.frame%30
	if a.mind.Action == panda.Settle {
		index = int(panda.Wake)
		phase = 29 - phase
	}
	left := a.mind.Left
	if a.mind.Action == panda.Turn {
		index = len(poses.Clips)
		if phase >= 15 {
			left = !left
		}
	}
	f := a.atlas.Frame(index, phase, a.profile.Local.Pixels(), left)
	if e := a.canvas.draw(a.window, pos, f); e != nil {
		a.failed = true
		u("PostQuitMessage").Call(1)
		alert(e.Error())
	}
}
func (a *app) refresh() {
	u("KillTimer").Call(a.window, 1)
	if a.hidden || a.focus {
		u("ShowWindow").Call(a.window, 0)
		return
	}
	a.paint()
	z := ^uintptr(1)
	if a.profile.Local.Top {
		z = ^uintptr(0)
	}
	u("SetWindowPos").Call(a.window, z, 0, 0, 0, 0, 0x53)
	a.schedule()
}
func (a *app) schedule() {
	if !a.paused && !a.held && !a.hidden && !a.focus && !a.menuOpen {
		u("SetTimer").Call(a.window, 1, uintptr(a.mind.Delay()), 0)
	}
}
func (a *app) proc(h, msg, w, l uintptr) uintptr {
	if a.window == 0 {
		return def(h, msg, w, l)
	}
	if a.taskbar != 0 && msg == a.taskbar {
		if !a.addTray() {
			a.focus = false
			a.hidden = false
			a.refresh()
		}
		return 0
	}
	switch msg {
	case wmTimer:
		// A non-activating window may miss mouse-up outside its visible region.
		// Only inspect the initiating mouse button while a press is in progress.
		if w == 2 && a.held {
			button := uintptr(1)
			if swapped, _, _ := u("GetSystemMetrics").Call(23); swapped != 0 {
				button = 2
			}
			state, _, _ := u("GetAsyncKeyState").Call(button)
			if state&0x8000 == 0 {
				return a.proc(h, wmLeftUp, 0, 0)
			}
			a.follow(cursor())
		}
		if w == 1 && !a.held && !a.paused && !a.focus && !a.hidden && !a.menuOpen {
			prev := a.mind.Action
			a.mind.Step(a.profile, a.area)
			a.frame++
			if prev != a.mind.Action {
				a.frame = 0
			}
			a.paint()
			a.schedule()
		}
	case wmDisplayChange, wmSettingChange:
		if !a.held && (msg == wmDisplayChange || w == 47) {
			a.recoverPosition()
			a.refresh()
		}
	case wmLeftDown:
		a.held = true
		u("KillTimer").Call(h, 1)
		a.drag = false
		a.start = cursor()
		a.origin = a.position()
		u("SetCapture").Call(h)
		u("SetTimer").Call(h, 2, 20, 0)
	case wmMoveMouse:
		if a.held {
			a.follow(cursor())
		}
	case wmLeftUp, wmCaptureChanged:
		if a.held {
			u("KillTimer").Call(h, 2)
			if msg == wmLeftUp {
				a.follow(cursor())
			}
			a.held = false
			u("ReleaseCapture").Call()
			if a.drag {
				a.recoverPosition()
				a.save()
			} else if !a.paused && msg == wmLeftUp {
				if a.mind.Action == panda.Sleep || a.mind.Action == panda.Settle {
					a.mind.Begin(panda.Wake)
				} else {
					a.mind.Stroke()
				}
				a.frame = 0
			}
			a.refresh()
		}
	case wmRightUp:
		a.menu()
	case wmTray:
		if l == wmRightUp || l == wmLeftUp {
			a.menu()
		}
	case 0x0010: // WM_CLOSE. Let loop release the tray icon before destroying the window.
		u("PostQuitMessage").Call(0)
	case wmDestroy:
		u("PostQuitMessage").Call(0)
	default:
		return def(h, msg, w, l)
	}
	return 0
}
func def(h, m, w, l uintptr) uintptr { v, _, _ := u("DefWindowProcW").Call(h, m, w, l); return v }

func (a *app) follow(pt image.Point) {
	delta := pt.Sub(a.start)
	if !a.drag && delta.X >= -3 && delta.X <= 3 && delta.Y >= -3 && delta.Y <= 3 {
		return
	}
	a.drag = true
	pos := a.origin.Add(delta)
	if pos == a.position() {
		return
	}
	a.mind.Offset = 0
	a.profile.Local.Anchor = pos
	a.paint()
}
