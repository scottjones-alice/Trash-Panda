package poses

import (
	"bytes"
	"image"
	"testing"
)

// Mean absolute RGBA difference in a 0..255 range. Closed clips should
// return to their starting pose. Wake deliberately connects two poses.
func difference(a, b *image.RGBA) float64 {
	sum := 0
	for i, x := range a.Pix {
		sum += max(int(x)-int(b.Pix[i]), int(b.Pix[i])-int(x))
	}
	return float64(sum) / float64(len(a.Pix))
}
func TestClips(t *testing.T) {
	var a Atlas
	neutral := a.Frame(0, 0, 160, false)
	asleep := a.Frame(2, 0, 160, false)
	for i, c := range append(append([]Clip{}, Clips...), Clip{"turn", 30}) {
		first := a.Frame(i, 0, 160, false)
		if a.sheet.Bounds() != image.Rect(0, 0, 1920, 1200) || c.MS < 25 {
			t.Fatal(c)
		}
		start, end := neutral, neutral
		if c.Name == "sleep" || c.Name == "wake" {
			start = asleep
		}
		if c.Name == "sleep" {
			end = asleep
		}
		if difference(first, start) > 0.5 {
			t.Errorf("%s entry delta %.3f", c.Name, difference(first, start))
		}
		last := first
		for j := 1; j < 30; j++ {
			next := a.Frame(i, j, 160, false)
			if bytes.Equal(last.Pix, next.Pix) || next.RGBAAt(0, 0).A != 0 || next.RGBAAt(88, 78).A == 0 {
				t.Fatalf("%s at %d", c.Name, j)
			}
			last = next
		}
		if difference(last, end) > 0.5 {
			t.Errorf("%s exit delta %.3f", c.Name, difference(last, end))
		}
		mirror := a.Frame(i, 0, 160, true)
		for x := range 160 {
			if first.RGBAAt(x, 72) != mirror.RGBAAt(159-x, 72) {
				t.Fatal(c, x)
			}
		}
	}
}
