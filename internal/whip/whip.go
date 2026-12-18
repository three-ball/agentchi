// Package whip counts the user's whip hits ("burst" and combo, the strike) and keeps the Hurry level that the
// optional "real whip" sends to the agent. It decides nothing about drawing: the frontend plays what Hit returns.
package whip

import (
	"fmt"
	"sync"
	"time"
)

const (
	// BurstGap is the longest pause inside one burst: hits less than this far apart belong together.
	BurstGap = 10 * time.Second
	// StrikeAfter is the number of hits in one burst after which Mochi goes on strike (the 16th hit).
	StrikeAfter = 15
	// StrikeFor is how long the strike lasts. It is only an animation: the agent keeps working.
	StrikeFor = 10 * time.Second
	// MaxHurry is the highest Hurry level.
	MaxHurry = 3
	// MaxCombo is the highest combo the pet shows.
	MaxCombo = 5
)

// Result is what one hit means for the pet.
type Result struct {
	Hits   int  `json:"hits"`            // hits so far in this burst (0 while Mochi is on strike and refuses)
	Combo  int  `json:"combo"`           // 2 to MaxCombo once the burst has two or more hits, else 0
	Strike bool `json:"strike"`          // this hit starts the strike
	Shake  bool `json:"shake,omitempty"` // Mochi is on strike and shakes her head: the hit is not counted
	Hurry  int  `json:"hurry"`           // the highest Hurry level among the sessions that were hit (0 when none)
}

// Whip keeps the state. The zero value is not usable, use New.
type Whip struct {
	mu        sync.Mutex
	now       func() time.Time
	last      time.Time
	hits      int
	strikeEnd time.Time
	hurry     map[string]int  // session key -> level
	pending   map[string]bool // session key -> the agent has not been told the current level yet
	briefed   map[string]bool // session key -> the general rules were already sent this turn
	notice    Notice
}

// Notice is the last Hurry the agent received. Seq grows with each delivery, so the dock can show a toast once.
type Notice struct {
	Seq   int    `json:"seq"`
	Level int    `json:"level"`
	Key   string `json:"key,omitempty"`
}

// New returns an empty Whip.
func New() *Whip { return NewClock(time.Now) }

// NewClock is New with a clock, for tests.
func NewClock(now func() time.Time) *Whip {
	return &Whip{now: now, hurry: map[string]int{}, pending: map[string]bool{}, briefed: map[string]bool{}}
}

// Hit registers one whip hit. keys are the sessions it reaches (empty when none is working) and real says whether
// the real whip is on: only then do the keys get a Hurry level to send.
func (w *Whip) Hit(keys []string, real bool) Result {
	w.mu.Lock()
	defer w.mu.Unlock()
	now := w.now()
	if now.Before(w.strikeEnd) {
		return Result{Shake: true}
	}
	newBurst := w.last.IsZero() || now.Sub(w.last) >= BurstGap
	if newBurst {
		w.hits = 0
	}
	w.last = now
	w.hits++
	res := Result{Hits: w.hits}
	if w.hits >= 2 {
		res.Combo = min(w.hits, MaxCombo)
	}
	if w.hits > StrikeAfter {
		res.Strike = true
		w.strikeEnd = now.Add(StrikeFor)
		w.hits = 0
		w.last = time.Time{} // the next hit after the strike starts a new burst
	}
	if real && newBurst {
		for _, k := range keys {
			if w.hurry[k] < MaxHurry {
				w.hurry[k]++
				w.pending[k] = true
			}
		}
	}
	for _, k := range keys {
		res.Hurry = max(res.Hurry, w.hurry[k])
	}
	return res
}

// Rules are the general rules sent with the first Hurry of a turn.
const Rules = "Agentchi whip: the user is impatient and wants this turn to finish sooner. " +
	"Be brisk: fewer tool calls, no optional exploration, no long explanations, no extra refactors. " +
	"Never skip required checks (tests, builds), never leave out requested work and never lower safety: " +
	"if something really needs more time, say so in one line."

// Take returns the text to add to the agent's context at its next PostToolUse (empty when there is nothing new) and
// remembers it was delivered.
func (w *Whip) Take(key string) string {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.pending[key] {
		return ""
	}
	delete(w.pending, key)
	lvl := w.hurry[key]
	w.notice = Notice{Seq: w.notice.Seq + 1, Level: lvl, Key: key}
	line := fmt.Sprintf("Hurry %d/%d.", lvl, MaxHurry)
	if w.briefed[key] {
		return line
	}
	w.briefed[key] = true
	return Rules + " " + line
}

// Reset forgets the Hurry of a session: its turn ended.
func (w *Whip) Reset(key string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.hurry, key)
	delete(w.pending, key)
	delete(w.briefed, key)
}

// Level returns the Hurry level of a session.
func (w *Whip) Level(key string) int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.hurry[key]
}

// LastNotice returns the last delivery.
func (w *Whip) LastNotice() Notice {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.notice
}

// StrikeLeft returns how long the strike still lasts (0 when none).
func (w *Whip) StrikeLeft() time.Duration {
	w.mu.Lock()
	defer w.mu.Unlock()
	return max(0, w.strikeEnd.Sub(w.now()))
}
