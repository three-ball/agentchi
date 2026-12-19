package state

import (
	"encoding/json"
	"os"
	"strings"
	"time"
)

// Usage is a token count with its estimated cost in US dollars.
type Usage struct {
	In         int64   `json:"in"`
	Out        int64   `json:"out"`
	CacheRead  int64   `json:"cacheRead"`
	CacheWrite int64   `json:"cacheWrite"`
	Cost       float64 `json:"cost"`
	Model      string  `json:"model,omitempty"` // the model that wrote most of the output
}

// Tokens is every token counted, cache included.
func (u Usage) Tokens() int64 { return u.In + u.Out + u.CacheRead + u.CacheWrite }

// Total is what was spent over a period.
type Total struct {
	Tokens int64   `json:"tokens"`
	Cost   float64 `json:"cost"`
}

// Price is US dollars per million tokens. Cache reads cost 0.1x the input price, cache writes 1.25x.
type Price struct{ In, Out float64 }

// Prices maps a model-name fragment ("opus", "sonnet", ...) to its price. The first fragment contained in the
// model name wins, so list the most specific ones first. Fallback applies to every other model.
type Prices struct {
	Models   []PriceEntry
	Fallback Price
}

// PriceEntry is one row of Prices.
type PriceEntry struct {
	Match string
	Price
}

// DefaultPrices are reference API prices: an estimate, not a bill (Pro and Max plans are not billed per token).
func DefaultPrices() Prices {
	return Prices{
		Models: []PriceEntry{
			{"opus-4-1", Price{15, 75}}, {"opus-4-0", Price{15, 75}}, {"opus-4-2", Price{15, 75}}, {"claude-opus-4", Price{5, 25}},
			{"opus", Price{5, 25}}, {"haiku", Price{1, 5}}, {"sonnet", Price{3, 15}}, {"fable", Price{3, 15}},
			{"gpt-5", Price{1.25, 10}}, {"codex", Price{1.25, 10}}, // OpenAI: cached input is billed at 0.1x too
		},
		Fallback: Price{3, 15},
	}
}

// LoadPrices adds the rows of a JSON file {"model-fragment": [input, output], ...} in front of the defaults.
// A missing or unreadable file keeps the defaults.
func LoadPrices(path string) Prices {
	p := DefaultPrices()
	b, err := os.ReadFile(path)
	if err != nil {
		return p
	}
	var m map[string][2]float64
	if json.Unmarshal(b, &m) != nil {
		return p
	}
	var rows []PriceEntry
	for k, v := range m {
		rows = append(rows, PriceEntry{strings.ToLower(k), Price{v[0], v[1]}})
	}
	p.Models = append(rows, p.Models...)
	return p
}

// For returns the price of model.
func (p Prices) For(model string) Price {
	model = strings.ToLower(model)
	for _, e := range p.Models {
		if strings.Contains(model, e.Match) {
			return e.Price
		}
	}
	return p.Fallback
}

// Cost estimates the dollars for u on model.
func (p Prices) Cost(model string, u Usage) float64 {
	pr := p.For(model)
	return (float64(u.In)*pr.In + float64(u.Out)*pr.Out + float64(u.CacheRead)*pr.In*0.1 + float64(u.CacheWrite)*pr.In*1.25) / 1e6
}

// addUsage sets the session's total from the per-model totals of a Stop hook, and adds the growth to today's total.
// The caller holds the lock.
func (s *Store) addUsage(cur *Session, by map[string]Usage) {
	var sum Usage
	var top int64
	for model, u := range by {
		sum.In += u.In
		sum.Out += u.Out
		sum.CacheRead += u.CacheRead
		sum.CacheWrite += u.CacheWrite
		sum.Cost += s.prices.Cost(model, u)
		if u.Out >= top {
			top, sum.Model = u.Out, model
		}
	}
	var before Usage
	if cur.Usage != nil {
		before = *cur.Usage
	} else if !cur.fresh {
		before = sum // first look at a session that was already running: only what it spends from now on counts
	}
	if day := s.now().Format(time.DateOnly); day != s.day {
		s.day, s.today = day, Total{}
	}
	s.today.Tokens += max(sum.Tokens()-before.Tokens(), 0)
	s.today.Cost += max(sum.Cost-before.Cost, 0)
	cur.Usage = &sum
}
