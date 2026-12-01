//go:build windows

package spinner

import (
	"context"
	"math"
	"sync/atomic"
	"time"

	"awake/internal/config"
	"awake/internal/winapi"
)

const (
	watchInterval = 500 * time.Millisecond
	spinInterval  = 30 * time.Millisecond // ~33 FPS smooth loading motion
	circleRadius  = 36.0                  // Radius in pixels around primary screen center
	angleStep     = 0.075                 // ~2.5s per full clockwise revolution
	moveTolerance = 2                     // Pixel tolerance before treating as user movement
)

type Spinner struct {
	enabled     atomic.Bool
	idleTimeout atomic.Int64 // stored as time.Duration nanoseconds
	notifyCh    chan struct{}
}

func New() *Spinner {
	s := &Spinner{
		notifyCh: make(chan struct{}, 1),
	}
	s.enabled.Store(true)
	s.idleTimeout.Store(int64(config.DefaultIdleTimeout))
	return s
}

func (s *Spinner) IsEnabled() bool {
	return s.enabled.Load()
}

func (s *Spinner) SetEnabled(enable bool) {
	if s.enabled.Swap(enable) == enable {
		return
	}
	s.signalChange()
}

func (s *Spinner) IdleTimeout() time.Duration {
	return time.Duration(s.idleTimeout.Load())
}

func (s *Spinner) SetIdleTimeout(d time.Duration) {
	clamped := config.ClampTimeout(d)
	if s.idleTimeout.Swap(int64(clamped)) == int64(clamped) {
		return
	}
	s.signalChange()
}

func (s *Spinner) signalChange() {
	select {
	case s.notifyCh <- struct{}{}:
	default:
	}
}

func absInt32(n int32) int32 {
	if n < 0 {
		return -n
	}
	return n
}

func UserMoved(curr, expected winapi.Point) bool {
	return absInt32(curr.X-expected.X) > moveTolerance || absInt32(curr.Y-expected.Y) > moveTolerance
}

func stopTimer(t *time.Timer) {
	if !t.Stop() {
		select {
		case <-t.C:
		default:
		}
	}
}

func (s *Spinner) Run(ctx context.Context) {
	lastPos, _ := winapi.GetCursorPos()
	lastUserActivity := time.Now()
	spinning := false
	angle := -math.Pi / 2

	timer := time.NewTimer(watchInterval)
	defer timer.Stop()
	if !s.IsEnabled() {
		stopTimer(timer)
	}

	for {
		if !s.IsEnabled() {
			select {
			case <-ctx.Done():
				return
			case <-s.notifyCh:
				if s.IsEnabled() {
					lastPos, _ = winapi.GetCursorPos()
					lastUserActivity = time.Now()
					spinning = false
					timer.Reset(watchInterval)
				}
			}
			continue
		}

		select {
		case <-ctx.Done():
			return

		case <-s.notifyCh:
			stopTimer(timer)
			spinning = false
			if s.IsEnabled() {
				lastPos, _ = winapi.GetCursorPos()
				lastUserActivity = time.Now()
				timer.Reset(watchInterval)
			}

		case <-timer.C:
			currPos, ok := winapi.GetCursorPos()
			if !ok {
				timer.Reset(watchInterval)
				continue
			}

			// Yield immediately if physical mouse moved
			if UserMoved(currPos, lastPos) {
				lastPos = currPos
				lastUserActivity = time.Now()
				spinning = false
				timer.Reset(watchInterval)
				continue
			}

			// Wait passively until the user-selected idle timeout has elapsed
			if time.Since(lastUserActivity) < s.IdleTimeout() {
				timer.Reset(watchInterval)
				continue
			}

			screenW, screenH := winapi.GetPrimaryScreenSize()
			if screenW <= 0 || screenH <= 0 {
				timer.Reset(watchInterval)
				continue
			}

			centerX := float64(screenW) / 2.0
			centerY := float64(screenH) / 2.0

			if !spinning {
				spinning = true
				angle = -math.Pi / 2 // Start at 12 o'clock and rotate clockwise
			} else {
				angle += angleStep
				if angle >= 2*math.Pi {
					angle -= 2 * math.Pi
				}
			}

			targetX := int32(math.Round(centerX + circleRadius*math.Cos(angle)))
			targetY := int32(math.Round(centerY + circleRadius*math.Sin(angle)))

			winapi.MoveMouseAbsolute(targetX, targetY, screenW, screenH)

			if updatedPos, ok := winapi.GetCursorPos(); ok {
				lastPos = updatedPos
			} else {
				lastPos = winapi.Point{X: targetX, Y: targetY}
			}

			timer.Reset(spinInterval)
		}
	}
}
