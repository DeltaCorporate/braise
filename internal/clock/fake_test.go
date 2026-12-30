package clock

import (
	"testing"
	"time"
)

func TestFakeFiresTimersInOrder(t *testing.T) {
	start := time.Date(2026, 12, 24, 20, 0, 0, 0, time.UTC)
	c := NewFake(start)
	late, early := c.After(2*time.Hour), c.After(time.Hour)
	c.Advance(90 * time.Minute)
	select {
	case at := <-early:
		if !at.Equal(start.Add(time.Hour)) {
			t.Fatalf("fired at %v", at)
		}
	default:
		t.Fatal("early timer did not fire")
	}
	select {
	case <-late:
		t.Fatal("late timer fired too soon")
	default:
	}
	stopped := c.AfterFunc(time.Minute, func() { t.Error("stopped timer fired") })
	if !stopped.Stop() || stopped.Stop() {
		t.Fatal("Stop must report true once")
	}
	c.Advance(time.Hour)
	if c.Pending() != 0 {
		t.Fatalf("%d timers left", c.Pending())
	}
}

func TestJumpShowsNoTimeInBetween(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := NewFake(start)
	end := start.Add(11 * time.Second)
	var seen []time.Time
	for _, d := range []time.Duration{time.Second, 5 * time.Second} {
		c.add(d, func(time.Time) { seen = append(seen, c.Now()) })
	}
	c.Jump(end)
	if len(seen) != 2 || !seen[0].Equal(end) || !seen[1].Equal(end) {
		t.Fatalf("timers saw %v, want %v twice", seen, end)
	}
}
