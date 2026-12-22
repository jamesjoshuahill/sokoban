package ui

import (
	"math"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jamesjoshuahill/sokoban/internal/game"
)

const (
	frameTime = 16 * time.Millisecond
	slideTime = 80 * time.Millisecond
	minSlide  = 24 * time.Millisecond
	glowTime  = 450 * time.Millisecond
	waveStep  = 90 * time.Millisecond
	beatTime  = 180 * time.Millisecond
)

type frameMsg struct {
	time time.Time
	id   int
}

// animator tracks what is moving on screen. It only affects drawing: the game
// has always moved on already, so a new move can cut an animation short.
type animator struct {
	enabled bool
	running bool // a frame is scheduled
	id      int  // identifies that frame, so that a dropped one is ignored
	now     time.Time

	step     game.Step
	stepped  time.Time
	stepTime time.Duration

	landed   time.Time // when the pushed box arrived on a goal
	wave     time.Time // start of a glow passing along the boxes
	waveSize int
	dance    time.Time // when the player starts dancing, until reset
}

// reset drops any animation in progress.
func (a *animator) reset() {
	*a = animator{enabled: a.enabled, id: a.id + 1, now: a.now}
}

// move animates a step. When keys arrive faster than slides finish, slides
// shorten to keep pace.
func (a *animator) move(now time.Time, s game.Step, home bool) {
	if !a.enabled {
		return
	}
	a.stepTime = max(minSlide, min(slideTime, now.Sub(a.stepped)))
	a.now, a.step, a.stepped = now, s, now
	a.landed = time.Time{}
	if home {
		a.landed = now.Add(a.stepTime)
	}
}

func (a *animator) startWave(now time.Time, boxes int) {
	if a.enabled {
		a.now, a.wave, a.waveSize = now, now.Add(slideTime), boxes
	}
}

// celebrate sends a wave along the boxes, then sets the player dancing.
func (a *animator) celebrate(now time.Time, boxes int) {
	if a.enabled {
		a.startWave(now, boxes)
		a.dance = a.waveEnd()
	}
}

func (a *animator) waveEnd() time.Time {
	return a.wave.Add(time.Duration(a.waveSize-1)*waveStep + glowTime)
}

// beat counts the beats danced so far. It reports false when not dancing.
func (a *animator) beat() (int, bool) {
	if a.dance.IsZero() || a.now.Before(a.dance) {
		return 0, false
	}
	return int(a.now.Sub(a.dance) / beatTime), true
}

// offset is how far, in terminal cells, moving pieces are drawn from their
// true position.
func (a *animator) offset(t tileset) (dx, dy int) {
	elapsed := a.now.Sub(a.stepped)
	if a.stepTime == 0 || elapsed >= a.stepTime {
		return 0, 0
	}
	if a.step.Outcome == game.Blocked {
		// Lean into the obstacle, where tiles are big enough for one
		// cell to be a small movement.
		if t.w >= 4 {
			dx = a.step.Dir.X
		}
		if t.h >= 3 {
			dy = a.step.Dir.Y
		}
		return dx, dy
	}
	left := 1 - float64(elapsed)/float64(a.stepTime)
	return -a.step.Dir.X * int(math.Round(left*float64(t.w))),
		-a.step.Dir.Y * int(math.Round(left*float64(t.h)))
}

// glow is how brightly box i shines, from 0 to 1.
func (a *animator) glow(i int) float64 {
	bright := 0.0
	if a.step.Outcome == game.Pushed && a.step.Box == i {
		bright = a.fade(a.landed)
	}
	if !a.wave.IsZero() {
		bright = max(bright, a.fade(a.wave.Add(time.Duration(i)*waveStep)))
	}
	return bright
}

func (a *animator) fade(start time.Time) float64 {
	elapsed := a.now.Sub(start)
	if start.IsZero() || elapsed < 0 || elapsed >= glowTime {
		return 0
	}
	return 1 - float64(elapsed)/float64(glowTime)
}

// waveReached reports whether the wave has got to box i.
func (a *animator) waveReached(i int) bool {
	return !a.now.Before(a.wave.Add(time.Duration(i) * waveStep))
}

// moving reports whether anything needs smooth motion. Dancing only changes on
// the beat, so it doesn't count.
func (a *animator) moving() bool {
	end := a.stepped.Add(a.stepTime)
	if !a.landed.IsZero() {
		end = a.landed.Add(glowTime)
	}
	if !a.wave.IsZero() {
		if w := a.waveEnd(); w.After(end) {
			end = w
		}
	}
	return a.now.Before(end)
}

// tick schedules the next frame if one is needed and not already coming.
func (a *animator) tick() tea.Cmd {
	if a.running {
		return nil
	}
	wait := frameTime
	if !a.moving() {
		if a.dance.IsZero() {
			return nil
		}
		wait = beatTime - a.now.Sub(a.dance)%beatTime
	}
	a.running = true
	id := a.id
	return tea.Tick(wait, func(t time.Time) tea.Msg { return frameMsg{t, id} })
}

func (a *animator) frame(f frameMsg) tea.Cmd {
	if f.id != a.id {
		return nil
	}
	a.now, a.running = f.time, false
	return a.tick()
}
