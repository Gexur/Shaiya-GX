package main

import "time"

// framePacer holds the loop to the player's frame limit. Deadlines advance by
// whole intervals so sleep overshoot does not accumulate.
type framePacer struct{ next time.Time }

// delay is how long to sleep at now before starting the next frame.
func (p *framePacer) delay(now time.Time, limit int) time.Duration {
	if limit <= 0 {
		p.next = time.Time{}
		return 0
	}
	interval := time.Second / time.Duration(limit)
	p.next = p.next.Add(interval)
	// A late or first frame restarts the schedule instead of bursting.
	if p.next.Before(now) || p.next.Sub(now) > interval {
		p.next = now
	}
	return p.next.Sub(now)
}

func (p *framePacer) wait(limit int) { time.Sleep(p.delay(time.Now(), limit)) }
