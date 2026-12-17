// Windows amd64 ABI. All window and GDI calls happen on the message thread.
package main

import (
	"fmt"
	"github.com/scottjones-alice/Trash-Panda/mobile/poses"
	"image"
	"syscall"
	"unsafe"
)

var (
	user   = syscall.NewLazyDLL("user32.dll")
	gdi    = syscall.NewLazyDLL("gdi32.dll")
	kernel = syscall.NewLazyDLL("kernel32.dll")
	notify = syscall.NewLazyDLL("shell32.dll").NewProc("Shell_NotifyIconW")
)

func u(name string) *syscall.LazyProc { return user.NewProc(name) }
func wide(s string) *uint16           { p, _ := syscall.UTF16PtrFromString(s); return p }

type point struct{ X, Y int32 }
type rect struct{ L, T, R, B int32 }
type monitorInfo struct {
	Size         uint32
	Bounds, Work rect
	Flags        uint32
}
type windowClass struct {
	Style                              uint32
	Proc                               uintptr
	ClassExtra, WindowExtra            int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Name                         *uint16
}
type message struct {
	Window  uintptr
	ID      uint32
	W, L    uintptr
	Time    uint32
	Pt      point
	Private uint32
}
type trayData struct {
	Size                uint32
	Window              uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, Mask         uint32
	Info                [256]uint16
	Timeout             uint32
	Title               [64]uint16
	InfoFlags           uint32
	GUID                [16]byte
	Balloon             uintptr
}

func cursor() image.Point {
	var p point
	u("GetCursorPos").Call(uintptr(unsafe.Pointer(&p)))
	return image.Pt(int(p.X), int(p.Y))
}
func workArea(p image.Point) image.Rectangle {
	// MonitorFromPoint receives a POINT by value on x64.
	xy := uintptr(uint32(p.X)) | uintptr(uint32(p.Y))<<32
	h, _, _ := u("MonitorFromPoint").Call(xy, 2)
	var m monitorInfo
	m.Size = uint32(unsafe.Sizeof(m))
	if ok, _, _ := u("GetMonitorInfoW").Call(h, uintptr(unsafe.Pointer(&m))); ok == 0 {
		u("SystemParametersInfoW").Call(48, 0, uintptr(unsafe.Pointer(&m.Work)), 0)
	}
	r := m.Work
	return image.Rect(int(r.L), int(r.T), int(r.R), int(r.B))
}

const size = 320

type surface struct {
	dc, bitmap, previous uintptr
	pixels               *[size * size]uint32
}

func (s *surface) init() error {
	s.dc, _, _ = gdi.NewProc("CreateCompatibleDC").Call(0)
	header := [10]uint32{40, size, ^uint32(size - 1), 1 | 32<<16}
	var bits *[size * size]uint32
	s.bitmap, _, _ = gdi.NewProc("CreateDIBSection").Call(s.dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	s.pixels = bits
	s.previous, _, _ = gdi.NewProc("SelectObject").Call(s.dc, s.bitmap)
	if s.dc == 0 || bits == nil || s.previous == 0 {
		return fmt.Errorf("cannot create drawing surface")
	}
	return nil
}
func (s *surface) close() {
	gdi.NewProc("SelectObject").Call(s.dc, s.previous)
	gdi.NewProc("DeleteObject").Call(s.bitmap)
	gdi.NewProc("DeleteDC").Call(s.dc)
}
func (s *surface) draw(hwnd uintptr, p image.Point, f *image.RGBA) error {
	for y := range f.Rect.Max.Y {
		for x := range f.Rect.Max.X {
			c := f.RGBAAt(x, y)
			s.pixels[y*size+x] = uint32(c.A)<<24 | uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B)
		}
	}
	dst, src, dimensions := point{int32(p.X), int32(p.Y)}, point{}, point{int32(f.Rect.Max.X), int32(f.Rect.Max.Y)}
	blend := [4]byte{0, 0, 255, 1}
	ok, _, e := u("UpdateLayeredWindow").Call(hwnd, 0, uintptr(unsafe.Pointer(&dst)), uintptr(unsafe.Pointer(&dimensions)), s.dc, uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&blend)), 2)
	if ok == 0 {
		return fmt.Errorf("drawing companion: %w", e)
	}
	return nil
}
func icon() uintptr {
	frame := new(poses.Atlas).Frame(0, 0, 32, false)
	var mask [128]byte
	var pixels [1024]uint32
	for i := range pixels {
		c := frame.RGBAAt(i%32, i/32-4)
		if c.A == 0 {
			mask[i/8] |= 128 >> (i % 8)
		}
		pixels[i] = uint32(c.A)<<24 | uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B)
	}
	h, _, _ := u("CreateIcon").Call(0, 32, 32, 1, 32, uintptr(unsafe.Pointer(&mask)), uintptr(unsafe.Pointer(&pixels)))
	return h
}
func alert(s string) {
	u("MessageBoxW").Call(0, uintptr(unsafe.Pointer(wide(s))), uintptr(unsafe.Pointer(wide("Trash Panda"))), 0x10)
}
