// Package poses shares the exact atlases shipped in the Expo application.
package poses

import (
	"embed"
	"encoding/json"
	"golang.org/x/image/draw"
	"image"
	"image/png"
)

//go:embed *.png clips.json
var data embed.FS

type Clip struct {
	Name string
	MS   int
}

var Clips []Clip

func init() {
	b, err := data.ReadFile("clips.json")
	if err != nil || json.Unmarshal(b, &Clips) != nil || len(Clips) != 15 {
		panic("invalid clip manifest")
	}
}

type Atlas struct {
	sheet image.Image
	index int
}

func (a *Atlas) Frame(index, phase, width int, left bool) *image.RGBA {
	if a.sheet == nil || a.index != index {
		name := "turn"
		if index != len(Clips) {
			name = Clips[index].Name
		}
		f, err := data.Open(name + ".png")
		if err != nil {
			panic(err)
		}
		defer f.Close()
		a.sheet, err = png.Decode(f)
		if err != nil {
			panic(err)
		}
		a.index = index
	}
	phase %= 30
	start := image.Pt(phase%6*320, phase/6*240)
	frame := image.NewRGBA(image.Rect(0, 0, width, width*3/4))
	draw.ApproxBiLinear.Scale(frame, frame.Bounds(), a.sheet, image.Rect(0, 0, 320, 240).Add(start), draw.Src, nil)
	if left {
		for y := 0; y < frame.Rect.Max.Y; y++ {
			for x := 0; x < width/2; x++ {
				r := width - 1 - x
				c := frame.RGBAAt(r, y)
				frame.SetRGBA(r, y, frame.RGBAAt(x, y))
				frame.SetRGBA(x, y, c)
			}
		}
	}
	return frame
}
