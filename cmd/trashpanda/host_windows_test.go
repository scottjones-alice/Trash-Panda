package main

import (
	"github.com/scottjones-alice/Trash-Panda/internal/panda"
	"github.com/scottjones-alice/Trash-Panda/mobile/poses"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

func TestTiming(t *testing.T) {
	for i, c := range poses.Clips {
		m := panda.New(0)
		m.Begin(panda.Action(i))
		if m.Delay() != c.MS {
			t.Fatal(c)
		}
	}
}
func TestLayout(t *testing.T) {
	if unsafe.Sizeof(trayData{}) != 976 || unsafe.Sizeof(message{}) != 48 || unsafe.Sizeof(windowClass{}) != 72 || unsafe.Sizeof(monitorInfo{}) != 40 {
		t.Fatal("unexpected ABI")
	}
}
func TestDesktop(t *testing.T) {
	if os.Getenv("PANDA_DESKTOP_TEST") != "1" {
		t.Skip("requires an interactive desktop")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	path := filepath.Join(t.TempDir(), "profile.json")
	p, e := panda.Load(path)
	if e != nil {
		t.Fatal(e)
	}
	a := &app{path: path, profile: p, mind: panda.New(123)}
	ran := false
	// A thread timer delivers assertions inside the actual Win32 message pump.
	callback := syscall.NewCallback(func(h, m, id, tm uintptr) uintptr {
		if ran || a.window == 0 {
			return 0
		}
		ran = true
		defer a.command(exit, image.Point{})
		visible := func() bool { r, _, _ := u("IsWindowVisible").Call(a.window); return r != 0 }
		if !visible() || a.failed || a.tray.Icon == 0 {
			t.Error("startup")
		}
		click := func(msg uintptr) { u("SendMessageW").Call(a.window, msg, 0, 0) }
		click(wmLeftDown)
		click(wmLeftUp)
		if a.mind.Action != panda.Pet {
			t.Error("pet")
		}
		here := cursor()
		a.command(pause, here)
		frame := a.frame
		u("SendMessageW").Call(a.window, wmTimer, 1, 0)
		if a.frame != frame {
			t.Error("paused tick")
		}
		a.command(pause, here)
		u("SendMessageW").Call(a.window, wmTimer, 1, 0)
		if a.frame == frame {
			t.Error("resume")
		}
		for _, id := range []uintptr{hide, focus} {
			a.command(id, here)
			if visible() {
				t.Error("hide", id)
			}
			a.command(id, here)
			if !visible() {
				t.Error("restore", id)
			}
		}
		a.held = true
		a.start = cursor()
		a.origin = a.position()
		a.follow(a.start.Add(image.Pt(90, 20)))
		if !a.drag || a.position() != a.origin.Add(image.Pt(90, 20)) {
			t.Error("fast drag")
		}
		click(wmCaptureChanged)
		if a.held {
			t.Error("capture release")
		}
		a.command(bring, here)
		a.command(resize, here)
		if a.profile.Local.Pixels() != 320 {
			t.Error("size")
		}
		a.command(feed, here)
		if a.mind.Action != panda.Eat {
			t.Error("feed")
		}
		a.command(play, here)
		if a.mind.Action != panda.Play {
			t.Error("play")
		}
		a.command(curiosity, here)
		a.command(sleepiness, here)
		if a.profile.Friend.Curiosity != cycle(p.Friend.Curiosity) || a.profile.Friend.Sleepiness != cycle(p.Friend.Sleepiness) {
			t.Error("traits")
		}
		a.command(lively, here)
		a.command(quiet, here)
		a.command(top, here)
		q, e := panda.Load(path)
		if e != nil || q != a.profile || q.Local.Top || !q.Local.Quiet || q.Local.Mischief != 2 {
			t.Error("options", e)
		}
		if a.failed {
			t.Error("drawing")
		}
		return 0
	})
	timer, _, _ := u("SetTimer").Call(0, 0, 350, callback)
	if timer == 0 {
		t.Fatal("test timer")
	}
	defer u("KillTimer").Call(0, timer)
	if e = a.loop(); e != nil || !ran {
		t.Fatal("loop", e)
	}
}
