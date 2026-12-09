package simulation

// Time represents virtual milliseconds, not wall-clock time.
type Time int64

type virtualClock struct {
	now Time
}

func (c *virtualClock) advance(to Time) {
	c.now = to
}
