package panda

import (
	crypto "crypto/rand"
	"encoding/json"
	"fmt"
	"image"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
)

type Companion struct {
	ID, Name              string
	Curiosity, Sleepiness int
}
type Device struct {
	Anchor             image.Point
	Placed, Top, Quiet bool
	Mischief           int
	Width              int
}
type Profile struct {
	Version int
	Friend  Companion
	Local   Device
}

func Load(path string) (Profile, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		var id [16]byte
		if _, err = crypto.Read(id[:]); err != nil {
			return Profile{}, err
		}
		return Profile{1, Companion{fmt.Sprintf("%x", id), "Pip", 25 + int(id[0])%51, 25 + int(id[1])%51}, Device{Top: true, Mischief: 1}}, nil
	}
	var p Profile
	if err != nil {
		return p, err
	}
	if err = json.Unmarshal(data, &p); err != nil {
		return p, err
	}
	f := p.Friend
	if p.Version != 1 || f.ID == "" || f.Name == "" || f.Curiosity < 0 || f.Curiosity > 100 || f.Sleepiness < 0 || f.Sleepiness > 100 || p.Local.Mischief < 0 || p.Local.Mischief > 2 || p.Local.Anchor.X < -1<<30 || p.Local.Anchor.X > 1<<30 || p.Local.Anchor.Y < -1<<30 || p.Local.Anchor.Y > 1<<30 {
		return p, fmt.Errorf("unsupported or invalid profile")
	}
	return p, nil
}
func (p Profile) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "profile-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), path)
}

const Size = 240

func (d Device) Pixels() int {
	if d.Width == 160 || d.Width == 320 {
		return d.Width
	}
	return Size
}
func (d Device) Fit(p image.Point, r image.Rectangle) image.Point {
	w := d.Pixels()
	return image.Pt(max(r.Min.X, min(p.X, r.Max.X-w)), max(r.Min.Y, min(p.Y, r.Max.Y-w*3/4)))
}

func Fit(p image.Point, r image.Rectangle) image.Point {
	return Device{}.Fit(p, r)
}

type Action int

const (
	Idle Action = iota
	Walk
	Sleep
	Pet
	Run
	Sit
	Wake
	Stretch
	Look
	Sniff
	Breathe
	Scratch
	Eat
	Rummage
	Play
	Settle
	Turn
)

type Mind struct {
	Action                 Action
	Left                   bool
	Offset                 int
	remaining              int
	pending                Action
	startOffset, endOffset int
	rng                    *rand.Rand
}

func New(seed uint64) *Mind { return &Mind{rng: rand.New(rand.NewPCG(seed, 42)), remaining: 3600} }

// Durations are model time, independent of the renderer.
func (m *Mind) Begin(a Action) { m.Action = a; m.remaining = 30 * m.Delay() }
func (m *Mind) Stroke()        { m.Begin(Pet) }
func (m *Mind) Rest()          { m.Begin(Idle) }
func (m *Mind) Moving() bool   { return m.Action == Walk || m.Action == Run || m.Action == Turn }
func (m *Mind) Delay() int {
	return [...]int{120, 45, 160, 65, 28, 110, 90, 95, 100, 80, 150, 68, 86, 70, 67, 90, 30}[m.Action]
}

func (m *Mind) Step(p Profile, area image.Rectangle) {
	d := p.Local
	if m.Moving() && (d.Quiet || d.Mischief == 0) {
		m.Rest()
	}
	m.remaining -= m.Delay()
	if m.remaining <= 0 {
		f := p.Friend
		switch {
		case m.Action == Turn:
			m.Left = !m.Left
			m.Begin(m.pending)
		case m.Action == Settle:
			m.Begin(Sleep)
			m.remaining *= 2 + f.Sleepiness/30
		case m.Action == Sleep:
			m.Begin(Wake)
		case m.Action != Idle && m.Action != Breathe:
			m.Rest()
		case m.rng.IntN(100) < 10+f.Sleepiness/3:
			m.Begin(Settle)
		case !d.Quiet && d.Mischief > 0 && m.rng.IntN(100) < 15+f.Curiosity/2+15*d.Mischief:
			m.Begin(Walk)
			if d.Mischief == 2 && m.rng.IntN(3) == 0 {
				m.Begin(Run)
			}
			// Select a direction with enough space before committing to a stride.
			distance := d.Pixels() * 50 / 320
			if m.Action == Run {
				distance *= 2
			}
			limit := 120 * d.Mischief
			lo := max(-limit, area.Min.X-d.Anchor.X)
			hi := min(limit, area.Max.X-d.Anchor.X-d.Pixels())
			left := m.rng.IntN(2) == 0
			if (left && m.Offset-lo < distance) || (!left && hi-m.Offset < distance) {
				left = m.Offset-lo > hi-m.Offset
			}
			m.startOffset = m.Offset
			m.endOffset = min(hi, m.Offset+distance)
			if left {
				m.endOffset = max(lo, m.Offset-distance)
			}
			if lo >= hi {
				m.Rest()
			} else if left != m.Left {
				m.pending = m.Action
				m.Begin(Turn)
			}
		case d.Quiet:
			m.Begin(Breathe)
		default:
			options := []Action{Sit, Stretch, Look, Sniff, Breathe, Scratch}
			if d.Mischief > 0 {
				options = append(options, Rummage, Play)
			}
			m.Begin(options[m.rng.IntN(len(options))])
		}
	}
	if m.Action == Walk || m.Action == Run {
		// Integrate the rig's smooth acceleration and deceleration ramps.
		t := float64(30-m.remaining/m.Delay()) / 29
		u := min(t, 1-t)
		progress := u - .1
		if u < .2 {
			v := 5 * u
			progress = .2 * v * v * v * (1 - v*.5)
		}
		progress /= .8
		if t > .5 {
			progress = 1 - progress
		}
		m.Offset = m.startOffset + int(math.Round(float64(m.endOffset-m.startOffset)*progress))
	}
}
