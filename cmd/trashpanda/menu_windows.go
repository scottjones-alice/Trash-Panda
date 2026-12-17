package main

import (
	"fmt"
	"github.com/scottjones-alice/Trash-Panda/internal/panda"
	"image"
	"unsafe"
)

const (
	pause = 1 + iota
	hide
	focus
	quiet
	top
	still
	gentle
	lively
	bring
	exit
	curiosity
	sleepiness
	resize
	feed
	play
)

func (a *app) menu() {
	if a.menuOpen || a.held {
		return
	}
	a.menuOpen = true
	defer func() { a.menuOpen = false; a.schedule() }()
	menu, _, _ := u("CreatePopupMenu").Call()
	defer u("DestroyMenu").Call(menu)
	item := func(id uintptr, label string, on bool) {
		flags := uintptr(0)
		if on {
			flags = 8
		}
		if id == 0 {
			flags = 0x800
		}
		u("AppendMenuW").Call(menu, flags, id, uintptr(unsafe.Pointer(wide(label))))
	}
	d := a.profile.Local
	item(feed, "Offer a snack", false)
	item(play, "Play", false)
	item(resize, fmt.Sprintf("Size: %d px (cycle)", d.Pixels()), false)
	item(0, "", false)
	item(pause, "&Pause", a.paused)
	item(hide, "&Hide", a.hidden)
	item(focus, "&Focus mode (hide and pause)", a.focus)
	item(quiet, "&Quiet mode (stay put)", d.Quiet)
	item(top, "Always on &top", d.Top)
	item(0, "", false)
	for i, s := range []string{"Mischief: &None", "Mischief: &Gentle", "Mischief: &Lively"} {
		item(still+uintptr(i), s, d.Mischief == i)
	}
	item(0, "", false)
	f := a.profile.Friend
	item(curiosity, fmt.Sprintf("&Curiosity: %d%%  (cycle)", f.Curiosity), false)
	item(sleepiness, fmt.Sprintf("&Sleepiness: %d%%  (cycle)", f.Sleepiness), false)
	item(0, "", false)
	item(bring, "&Bring here", false)
	item(exit, "E&xit", false)
	pos := cursor()
	u("SetForegroundWindow").Call(a.window)
	id, _, _ := u("TrackPopupMenu").Call(menu, 0x102, uintptr(pos.X), uintptr(pos.Y), 0, a.window, 0)
	u("PostMessageW").Call(a.window, 0, 0, 0)
	if id != 0 {
		a.command(id, pos)
	}
}
func (a *app) command(id uintptr, pos image.Point) {
	d := &a.profile.Local
	switch id {
	case feed, play:
		if a.paused || a.focus || a.hidden {
			return
		}
		a.frame = 0
		if id == feed {
			a.mind.Begin(panda.Eat)
		} else {
			a.mind.Begin(panda.Play)
		}
	case resize:
		if a.mind.Moving() {
			a.mind.Rest()
			a.frame = 0
		}
		old := d.Pixels()
		d.Width = map[int]int{160: 240, 240: 320, 320: 160}[old]
		d.Anchor = d.Anchor.Add(image.Pt((old-d.Width)/2, (old-d.Width)*3/4))
		a.recoverPosition()
	case pause:
		a.paused = !a.paused
	case hide:
		a.hidden = !a.hidden
	case focus:
		a.focus = !a.focus
	case quiet:
		d.Quiet = !d.Quiet
	case top:
		d.Top = !d.Top
	case still, gentle, lively:
		if a.mind.Moving() {
			a.mind.Rest()
			a.frame = 0
		}
		d.Mischief = int(id - still)
		a.mind.Offset = 0
	case curiosity:
		a.profile.Friend.Curiosity = cycle(a.profile.Friend.Curiosity)
	case sleepiness:
		a.profile.Friend.Sleepiness = cycle(a.profile.Friend.Sleepiness)
	case bring:
		if a.mind.Moving() {
			a.mind.Rest()
			a.frame = 0
		}
		a.focus = false
		a.hidden = false
		a.area = workArea(pos)
		d.Anchor = d.Fit(pos.Sub(image.Pt(d.Pixels()/2, d.Pixels()*3/8)), a.area)
		d.Placed = true
		a.mind.Offset = 0
	case exit:
		u("PostQuitMessage").Call(0)
		return
	}
	if (d.Quiet || d.Mischief == 0) && a.mind.Moving() {
		a.mind.Rest()
	}
	if id != pause && id != hide && id != focus {
		a.save()
	}
	a.refresh()
}

// Cycle between gentle, moderate and strong inclinations.
func cycle(n int) int {
	if n < 20 || n >= 80 {
		return 20
	}
	if n < 50 {
		return 50
	}
	return 80
}
