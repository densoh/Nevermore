package objects

import (
	"strconv"
	"time"
)

type Effect struct {
	startTime time.Time
	length    time.Duration

	lastTrigger time.Time
	interval    int
	triggers    int
	effect      func(triggers int)
	effectOff   func()
	magnitude   int
	stacks      int
	// warned is set once the expiry warning has been sent, and cleared
	// whenever the effect again has more than the warning window left.
	warned bool
}

func (e *Effect) AlterTime(duration float64) {
	e.length = time.Duration(duration * float64(time.Second))
}

func (e *Effect) ExtendDuration(duration float64) {
	calc := e.length - (e.length - (time.Now().Sub(e.startTime)))
	e.length = time.Duration(duration)*time.Second - time.Duration(calc.Seconds())
}

// Extend adds seconds to the effect's total length, never letting the total
// exceed maxLength seconds. It returns the seconds actually added.
func (e *Effect) Extend(seconds int, maxLength int) int {
	limit := time.Duration(maxLength) * time.Second
	newLength := e.length + time.Duration(seconds)*time.Second
	if newLength > limit {
		newLength = limit
	}
	if newLength <= e.length {
		return 0
	}
	added := newLength - e.length
	e.length = newLength
	return int(added.Seconds())
}

func NewEffect(length string, interval int, magnitude int, effect func(triggers int), effectOff func()) *Effect {
	lengthTime, _ := strconv.Atoi(length)
	parseLength := time.Duration(lengthTime) * time.Second
	return &Effect{time.Now(),
		parseLength,
		time.Now(),
		interval,
		0,
		effect,
		effectOff,
		magnitude,
		1,
		false}
}

func (e *Effect) RunEffect() {
	e.effect(e.triggers)
	e.triggers += 1
	e.lastTrigger = time.Now()
}

func (e *Effect) Reset(t string) {
	lengthTime, _ := strconv.Atoi(t)
	parseLength := time.Duration(lengthTime) * time.Second
	e.startTime = time.Now()
	e.length = parseLength
	e.triggers = 0
}

// Refresh restarts the effect's duration without resetting its trigger count,
// so a stacking effect keeps ticking on schedule.
func (e *Effect) Refresh(t string) {
	lengthTime, _ := strconv.Atoi(t)
	e.startTime = time.Now()
	e.length = time.Duration(lengthTime) * time.Second
}

// AddStack raises the stack count by one up to maxStacks and returns the new
// count.
func (e *Effect) AddStack(maxStacks int) int {
	if e.stacks < maxStacks {
		e.stacks++
	}
	return e.stacks
}

func (e *Effect) Stacks() int {
	return e.stacks
}

func (e *Effect) TimeRemaining() float64 {
	calc := e.length - (time.Now().Sub(e.startTime))
	return calc.Seconds()
}

func (e *Effect) LastTriggerInterval() int {
	lTrigger := time.Now().Sub(e.lastTrigger)
	calc := e.interval - int(lTrigger.Seconds())
	return calc
}

// ReturnEffectProps Function to return only the modifiable properties
func (e *Effect) ReturnEffectProps() map[string]interface{} {
	serialList := map[string]interface{}{
		"timeRemaining": e.TimeRemaining(),
		"magnitude":     e.magnitude,
		"stacks":        e.stacks,
	}
	return serialList
}
