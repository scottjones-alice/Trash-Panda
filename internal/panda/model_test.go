package panda

import (
	"image"
	"os"
	"path/filepath"
	"testing"
)

func TestProfile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.json")
	p, e := Load(path)
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 3; i++ {
		p.Local.Mischief = i
		if e = p.Save(path); e != nil {
			t.Fatal(e)
		}
		q, e := Load(path)
		if e != nil || q != p {
			t.Fatal(q, e)
		}
	}
	os.WriteFile(path, []byte("{}"), 0600)
	if _, e = Load(path); e == nil {
		t.Fatal("invalid profile accepted")
	}
}
func TestSimulation(t *testing.T) {
	r := image.Rect(-1920, -300, 0, 780)
	p := Profile{Friend: Companion{Curiosity: 60, Sleepiness: 40}, Local: Device{Anchor: image.Pt(-260, 0), Mischief: 2}}
	a, b := New(9), New(9)
	seen := map[Action]bool{}
	for i := 0; i < 20000; i++ {
		a.Step(p, r)
		b.Step(p, r)
		seen[a.Action] = true
		x := p.Local.Anchor.Add(image.Pt(a.Offset, 0))
		if a.Action != b.Action || a.Offset != b.Offset || Fit(x, r) != x || a.Offset < -240 {
			t.Fatal(i, a, b)
		}
	}
	if len(seen) != 15 {
		t.Fatal(seen)
	}
	a.Stroke()
	if a.Action != Pet {
		t.Fatal(a)
	}
	p.Local.Quiet = true
	for range 2000 {
		a.Step(p, r)
		if a.Moving() {
			t.Fatal("quiet walk")
		}
	}
	if Fit(image.Pt(3000, -600), r) != image.Pt(-Size, -300) {
		t.Fatal("recovery")
	}
}

func TestTraitsAndLimits(t *testing.T) {
	count := func(curiosity, sleepiness, mischief int) map[Action]int {
		p := Profile{Friend: Companion{Curiosity: curiosity, Sleepiness: sleepiness}, Local: Device{Anchor: image.Pt(500, 500), Mischief: mischief}}
		a := New(42)
		totals := map[Action]int{}
		for range 50000 {
			a.Step(p, image.Rect(0, 0, 1920, 1080))
			if a.Offset < -120*mischief || a.Offset > 120*mischief {
				t.Fatal(a)
			}
			totals[a.Action] += a.Delay()
		}
		return totals
	}
	if count(100, 0, 0)[Walk] != 0 {
		t.Fatal("mischief disabled")
	}
	if count(100, 0, 1)[Walk] <= count(0, 0, 1)[Walk] {
		t.Fatal("curiosity")
	}
	if count(50, 100, 1)[Sleep] <= count(50, 0, 1)[Sleep] {
		t.Fatal("sleepiness")
	}
}

func TestSizes(t *testing.T) {
	for _, width := range []int{160, 240, 320} {
		d := Device{Width: width}
		if d.Fit(image.Pt(99, 99), image.Rect(-1280, -500, 0, 0)) != image.Pt(-width, -width*3/4) {
			t.Fatal(width)
		}
	}
}

func TestDirectionNeedsTurn(t *testing.T) {
	m := New(5)
	p := Profile{Local: Device{Mischief: 2, Width: 320, Anchor: image.Pt(800, 100)}}
	area := image.Rect(0, 0, 1920, 1080)
	turns := 0
	for range 10000 {
		old := *m
		m.Step(p, area)
		if old.Left != m.Left {
			if old.Action != Turn || !m.Moving() {
				t.Fatal("instant reversal")
			}
			turns++
		}
		delta := m.Offset - old.Offset
		if delta < -5 || delta > 5 || delta != 0 && (m.Action == Turn || m.Left != (delta < 0)) {
			t.Fatal("stride", delta, m.Action)
		}
	}
	if turns == 0 {
		t.Fatal("no turns")
	}
}
