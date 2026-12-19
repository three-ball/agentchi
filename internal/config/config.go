// Package config remembers where the pet window was left.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Anchor is the bottom-right corner of the window in screen pixels. The
// window grows up and to the left from this point, so the pet never moves
// when the panel opens.
type Anchor struct {
	Right  int `json:"right"`
	Bottom int `json:"bottom"`
}

// DefaultPath is ~/.config/agentchi/window.json (or the OS equivalent).
func DefaultPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "agentchi", "window.json")
}

// Load returns the saved anchor, or ok=false when there is none.
func Load(path string) (a Anchor, ok bool) {
	if path == "" {
		return a, false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return a, false
	}
	if json.Unmarshal(b, &a) != nil || a.Right == 0 || a.Bottom == 0 {
		return Anchor{}, false
	}
	return a, true
}

// Save writes the anchor, creating the folder if needed.
func Save(path string, a Anchor) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, _ := json.Marshal(a)
	return os.WriteFile(path, b, 0o644)
}

// Host is a remote machine whose hooks reach Agentchi through an SSH reverse tunnel.
type Host struct {
	SSH        string `json:"ssh"`                   // anything `ssh` accepts: alias, user@host, ...
	RemotePort int    `json:"remote_port,omitempty"` // port on the remote loopback, default 47821
}

// Port returns the remote port to listen on.
func (h Host) Port(def int) int {
	if h.RemotePort > 0 {
		return h.RemotePort
	}
	return def
}

// HostsPath is ~/.config/agentchi/hosts.json next to the window config.
func HostsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "agentchi", "hosts.json")
}

// LoadHosts returns the configured remote hosts (none if the file is missing).
func LoadHosts(path string) ([]Host, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) || path == "" {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var f struct {
		Hosts []Host `json:"hosts"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	return f.Hosts, nil
}

// SaveHosts writes the host list.
func SaveHosts(path string, hosts []Host) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(struct {
		Hosts []Host `json:"hosts"`
	}{hosts}, "", "  ")
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// AddHost adds ssh to the list if it is not there yet.
func AddHost(hosts []Host, ssh string) ([]Host, bool) {
	for _, h := range hosts {
		if h.SSH == ssh {
			return hosts, false
		}
	}
	return append(hosts, Host{SSH: ssh}), true
}

// RemoveHost drops ssh from the list.
func RemoveHost(hosts []Host, ssh string) ([]Host, bool) {
	var out []Host
	for _, h := range hosts {
		if h.SSH != ssh {
			out = append(out, h)
		}
	}
	return out, len(out) != len(hosts)
}

// Area is a rectangle of usable screen space (a monitor's work area).
type Area struct{ X, Y, W, H int }

// Clamp moves anchor a so a w×h window stays fully inside the area nearest to
// the window's centre. With no areas it returns a unchanged.
func Clamp(a Anchor, w, h int, areas []Area) Anchor {
	if len(areas) == 0 {
		return a
	}
	cx, cy := a.Right-w/2, a.Bottom-h/2
	best, bestD := areas[0], -1
	for _, r := range areas {
		dx := max(r.X-cx, 0, cx-(r.X+r.W))
		dy := max(r.Y-cy, 0, cy-(r.Y+r.H))
		if d := dx*dx + dy*dy; bestD < 0 || d < bestD {
			best, bestD = r, d
		}
	}
	a.Right = min(max(a.Right, best.X+w), best.X+best.W)
	a.Bottom = min(max(a.Bottom, best.Y+h), best.Y+best.H)
	return a
}

// Rect is a window rectangle in screen pixels.
type Rect struct{ X, Y, W, H int }

// Layout is where the window goes for a requested size, and which way it grows.
type Layout struct {
	X, Y         int
	FlipX, FlipY bool // true: the window grows right / down from the pet instead of left / up
}

// Place puts a w×h window around the pet. home is the window rectangle when
// only the pet is shown; the pet keeps its screen position whatever the size.
// By default the window grows up and to the left. When that would leave the
// monitor nearest to the pet, it grows down and/or to the right instead.
// If neither way fits (a window bigger than the monitor) it grows the default
// way and is pulled back inside as far as it can.
func Place(home Rect, w, h int, areas []Area) Layout {
	l := Layout{X: home.X + home.W - w, Y: home.Y + home.H - h}
	if len(areas) == 0 {
		return l
	}
	a := nearestArea(home, areas)
	if l.X < a.X {
		if fx := home.X; fx+w <= a.X+a.W || fx-a.X < a.X-l.X {
			l.X, l.FlipX = fx, true
		}
	}
	if l.Y < a.Y {
		if fy := home.Y; fy+h <= a.Y+a.H || fy-a.Y < a.Y-l.Y {
			l.Y, l.FlipY = fy, true
		}
	}
	// Last resort for oversized windows (and a pet dropped half off screen).
	l.X = min(max(l.X, a.X), max(a.X, a.X+a.W-w))
	l.Y = min(max(l.Y, a.Y), max(a.Y, a.Y+a.H-h))
	return l
}

func nearestArea(r Rect, areas []Area) Area {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	best, bestD := areas[0], -1
	for _, a := range areas {
		dx := max(a.X-cx, 0, cx-(a.X+a.W))
		dy := max(a.Y-cy, 0, cy-(a.Y+a.H))
		if d := dx*dx + dy*dy; bestD < 0 || d < bestD {
			best, bestD = a, d
		}
	}
	return best
}

// Settings are the choices made in the menu. The zero value means "defaults".
type Settings struct {
	Lang  string `json:"lang,omitempty"`  // "vi", "en", or empty to follow AGENTCHI_LANG / LANG
	Scale int    `json:"scale,omitempty"` // pet size: 2 to 6 times the 32 px sprite (3 is the default)
	Theme string `json:"theme,omitempty"` // "mochi" (default), "honey" or "jelly"
	Sound string `json:"sound,omitempty"` // "off", "low", "mid" (default) or "high": volume of the 8-bit sounds

	// Moods (v0.7). Minutes of 0 mean the default; -1 means off.
	Hungry    int    `json:"hungry,omitempty"`     // idle minutes in working hours before Mochi gets hungry (default 45)
	Doze      int    `json:"doze,omitempty"`       // minutes of one working turn before Mochi dozes off (default 10)
	Lunch     string `json:"lunch,omitempty"`      // "HH:MM" of the lunch reminder (default 12:00), "off" to skip it
	Leave     string `json:"leave,omitempty"`      // "HH:MM" of the leave reminder (default 17:30), "off" to skip it
	HideCost  bool   `json:"hide_cost,omitempty"`  // do not show tokens and the estimated cost
	TestToast bool   `json:"test_toast,omitempty"` // show a toast when a test passes (the sunglasses always show)

	RealWhip bool `json:"real_whip,omitempty"` // the whip also hurries Claude (off by default: the whip is only an effect)

	// Reply cards (v0.9): when an agent stops, the dock offers these replies for a while; a tap makes the Stop hook
	// answer decision:block with the text, so the agent carries on without typing.
	ReplyWait      int      `json:"reply_wait,omitempty"`      // seconds the Stop hook waits for a tap (default 30), -1 = off
	ReplyTemplates []string `json:"reply_templates,omitempty"` // lines "Label | text" or just "text"; empty = DefaultReplies

	// Care (v0.9). 0 means the default, -1 off.
	LowQuota int `json:"low_quota,omitempty"` // remind when this percent of the quota (or less) is left (default 25)
	Break    int `json:"break,omitempty"`     // minutes of continuous work before the stretch reminder (default 90)
	Water    int `json:"water,omitempty"`     // minutes between drink-water reminders (default 60)
}

// Defaults and choices of the care reminders.
const (
	DefaultLowQuota = 25
	DefaultBreak    = 90
	DefaultWater    = 60
)

// Choices Settings offers (-1 is off).
var (
	LowQuotaChoices = []int{-1, 10, 25, 50}
	BreakChoices    = []int{-1, 45, 60, 90, 120}
	WaterChoices    = []int{-1, 30, 45, 60, 90}
)

func orDefault(v, def int) int {
	switch {
	case v < 0:
		return 0
	case v == 0:
		return def
	}
	return v
}

// LowQuotaPct is the percent of quota left at which the dock warns, 0 when off.
func (s Settings) LowQuotaPct() int { return orDefault(s.LowQuota, DefaultLowQuota) }

// BreakMin is the minutes of continuous work before the stretch reminder, 0 when off.
func (s Settings) BreakMin() int { return orDefault(s.Break, DefaultBreak) }

// WaterMin is the minutes between the drink-water reminders, 0 when off.
func (s Settings) WaterMin() int { return orDefault(s.Water, DefaultWater) }

// Template is one reply the dock offers when an agent stops.
type Template struct {
	Label string `json:"label"`
	Text  string `json:"-"` // sent to the agent; never leaves the app except through the Stop hook
}

// Limits of the reply cards.
const (
	DefaultReplyWait = 30
	MaxTemplates     = 6
	MaxLabelRunes    = 24
	MaxTextRunes     = 500
)

// ReplyWaitChoices are the seconds Settings offers (-1 is off).
var ReplyWaitChoices = []int{-1, 15, 30, 60, 120}

// DefaultReplies are the templates until the user writes their own.
var DefaultReplies = []string{
	"LGTM | LGTM. Looks good to me, carry on with whatever is left.",
	"Commit & Push | Commit and push these changes with a clear commit message.",
	"Review | Review your own changes once more: bugs, edge cases, missing tests. Report what you find.",
}

// ReplySeconds returns how long the Stop hook waits for a tap, or 0 when reply cards are off.
func (s Settings) ReplySeconds() int {
	switch {
	case s.ReplyWait < 0:
		return 0
	case s.ReplyWait == 0:
		return DefaultReplyWait
	}
	return s.ReplyWait
}

// ParseTemplate splits "Label | text" (or just "text", whose label is its first words). ok is false for a blank line.
func ParseTemplate(line string) (t Template, ok bool) {
	line = strings.TrimSpace(line)
	if line == "" {
		return t, false
	}
	t.Label, t.Text = line, line
	if i := strings.Index(line, "|"); i >= 0 {
		t.Label, t.Text = strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+1:])
		if t.Text == "" {
			t.Text = t.Label
		}
		if t.Label == "" {
			t.Label = t.Text
		}
	}
	t.Label, t.Text = clipRunes(t.Label, MaxLabelRunes), clipRunes(t.Text, MaxTextRunes)
	return t, true
}

func clipRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return strings.TrimSpace(string(r[:n]))
	}
	return s
}

// Templates returns the reply templates in use: the user's lines, or DefaultReplies when there are none.
func (s Settings) Templates() []Template {
	lines := s.ReplyTemplates
	if len(lines) == 0 {
		lines = DefaultReplies
	}
	var out []Template
	for _, l := range lines {
		if t, ok := ParseTemplate(l); ok {
			out = append(out, t)
			if len(out) == MaxTemplates {
				break
			}
		}
	}
	return out
}

// Defaults of the moods.
const (
	DefaultHungry = 45
	DefaultDoze   = 10
	DefaultLunch  = "12:00"
	DefaultLeave  = "17:30"
)

// HungryChoices and DozeChoices are the minutes Settings offers (-1 is off).
var (
	HungryChoices = []int{-1, 30, 45, 60}
	DozeChoices   = []int{-1, 5, 10, 15, 30}
)

// ClockOK reports whether v is "HH:MM" (24 hours).
func ClockOK(v string) bool {
	_, err := time.Parse("15:04", v)
	return err == nil
}

// HungryMin returns the idle minutes before hunger, or 0 when it is off.
func (s Settings) HungryMin() int {
	if s.Hungry < 0 {
		return 0
	}
	if s.Hungry == 0 {
		return DefaultHungry
	}
	return s.Hungry
}

// DozeMin returns the minutes of a working turn before dozing, or 0 when it is off.
func (s Settings) DozeMin() int {
	if s.Doze < 0 {
		return 0
	}
	if s.Doze == 0 {
		return DefaultDoze
	}
	return s.Doze
}

// LunchAt returns the lunch reminder time ("" when it is off).
func (s Settings) LunchAt() string { return clockOr(s.Lunch, DefaultLunch) }

// LeaveAt returns the leave reminder time ("" when it is off).
func (s Settings) LeaveAt() string { return clockOr(s.Leave, DefaultLeave) }

func clockOr(v, def string) string {
	switch {
	case v == "off":
		return ""
	case ClockOK(v):
		return v
	}
	return def
}

// Themes lists the pet themes in the order Settings shows them. Each has frontend/assets/themes/<name>.
var Themes = []string{"mochi", "honey", "jelly"}

// Sounds lists the sound levels in the order Settings shows them.
var Sounds = []string{"off", "low", "mid", "high"}

// Scale limits: 2x (64 px) up to 6x (192 px).
const (
	MinScale = 2
	MaxScale = 6
)

// DefaultTheme and DefaultSound apply when nothing was chosen.
const (
	DefaultTheme = "mochi"
	DefaultSound = "mid"
)

// ValidTheme reports whether name is a known theme.
func ValidTheme(name string) bool { return slices.Contains(Themes, name) }

// ValidSound reports whether name is a known sound level.
func ValidSound(name string) bool { return slices.Contains(Sounds, name) }

// DefaultScale is the design's pet size (96 px).
const DefaultScale = 3

// Normalize drops values the app does not know.
func (s Settings) Normalize() Settings {
	if s.Lang != "vi" && s.Lang != "en" {
		s.Lang = ""
	}
	if s.Scale < MinScale || s.Scale > MaxScale {
		s.Scale = DefaultScale
	}
	if !ValidTheme(s.Theme) {
		s.Theme = DefaultTheme
	}
	if !ValidSound(s.Sound) {
		s.Sound = DefaultSound
	}
	if s.Hungry != 0 && !slices.Contains(HungryChoices, s.Hungry) && (s.Hungry < 5 || s.Hungry > 600) {
		s.Hungry = 0
	}
	if s.Doze != 0 && !slices.Contains(DozeChoices, s.Doze) && (s.Doze < 1 || s.Doze > 600) {
		s.Doze = 0
	}
	if s.Lunch != "off" && !ClockOK(s.Lunch) {
		s.Lunch = ""
	}
	if s.Leave != "off" && !ClockOK(s.Leave) {
		s.Leave = ""
	}
	if s.ReplyWait != 0 && !slices.Contains(ReplyWaitChoices, s.ReplyWait) {
		s.ReplyWait = 0
	}
	for _, c := range []struct {
		v       *int
		choices []int
	}{{&s.LowQuota, LowQuotaChoices}, {&s.Break, BreakChoices}, {&s.Water, WaterChoices}} {
		if *c.v != 0 && !slices.Contains(c.choices, *c.v) {
			*c.v = 0
		}
	}
	var lines []string
	for _, l := range s.ReplyTemplates {
		if _, ok := ParseTemplate(l); ok {
			lines = append(lines, strings.TrimSpace(l))
		}
	}
	if len(lines) > MaxTemplates {
		lines = lines[:MaxTemplates]
	}
	s.ReplyTemplates = lines
	return s
}

// SettingsPath is ~/.config/agentchi/settings.json next to the window config.
func SettingsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "agentchi", "settings.json")
}

// LoadSettings returns the saved settings, or the defaults when there are none.
func LoadSettings(path string) Settings {
	var s Settings
	if path != "" {
		if b, err := os.ReadFile(path); err == nil {
			_ = json.Unmarshal(b, &s)
		}
	}
	return s.Normalize()
}

// SaveSettings writes the settings, creating the folder if needed.
func SaveSettings(path string, s Settings) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(s.Normalize(), "", "  ")
	return os.WriteFile(path, append(b, '\n'), 0o644)
}
