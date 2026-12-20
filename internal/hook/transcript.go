package hook

import (
	"bufio"
	"encoding/json"
	"os"

	"github.com/three-ball/agentchi/internal/state"
)

// TranscriptUsage adds up the token usage in a transcript on this machine, the Go twin of the python3 snippet the
// Linux Stop hook runs (install.usageScript, codexUsageScript). Windows hooks cannot run python, so the server does it.
// It returns nil when the file cannot be read or holds no usage.
func TranscriptUsage(path, agent string) map[string]state.Usage {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 64<<20)
	if agent == "codex" {
		return codexUsage(sc)
	}
	return claudeUsage(sc)
}

type claudeLine struct {
	Type        string `json:"type"`
	UUID        string `json:"uuid"`
	IsSidechain bool   `json:"isSidechain"`
	Message     struct {
		ID    string `json:"id"`
		Model string `json:"model"`
		Usage *struct {
			In         int64 `json:"input_tokens"`
			Out        int64 `json:"output_tokens"`
			CacheRead  int64 `json:"cache_read_input_tokens"`
			CacheWrite int64 `json:"cache_creation_input_tokens"`
		} `json:"usage"`
	} `json:"message"`
}

func claudeUsage(sc *bufio.Scanner) map[string]state.Usage {
	type entry struct {
		model string
		u     state.Usage
	}
	byMsg := map[string]entry{} // the transcript repeats a message while it streams: the last one wins
	for sc.Scan() {
		var l claudeLine
		if json.Unmarshal(sc.Bytes(), &l) != nil || l.Type != "assistant" || l.IsSidechain || l.Message.Usage == nil {
			continue
		}
		id := l.Message.ID
		if id == "" {
			id = l.UUID
		}
		u := l.Message.Usage
		byMsg[id] = entry{l.Message.Model, state.Usage{In: u.In, Out: u.Out, CacheRead: u.CacheRead, CacheWrite: u.CacheWrite}}
	}
	if len(byMsg) == 0 {
		return nil
	}
	out := map[string]state.Usage{}
	for _, e := range byMsg {
		t := out[e.model]
		t.In += e.u.In
		t.Out += e.u.Out
		t.CacheRead += e.u.CacheRead
		t.CacheWrite += e.u.CacheWrite
		out[e.model] = t
	}
	return out
}

type codexLine struct {
	Type    string `json:"type"`
	Payload struct {
		Type  string `json:"type"`
		Model string `json:"model"`
		Info  *struct {
			Total struct {
				In     int64 `json:"input_tokens"`
				Cached int64 `json:"cached_input_tokens"`
				Out    int64 `json:"output_tokens"`
			} `json:"total_token_usage"`
		} `json:"info"`
	} `json:"payload"`
}

func codexUsage(sc *bufio.Scanner) map[string]state.Usage {
	var model string
	var total *state.Usage
	for sc.Scan() {
		var l codexLine
		if json.Unmarshal(sc.Bytes(), &l) != nil {
			continue
		}
		switch {
		case l.Type == "turn_context" && l.Payload.Model != "":
			model = l.Payload.Model
		case l.Type == "event_msg" && l.Payload.Type == "token_count" && l.Payload.Info != nil:
			t := l.Payload.Info.Total // input tokens include the cached ones, so those are split off
			in := t.In - t.Cached
			if in < 0 {
				in = 0
			}
			total = &state.Usage{In: in, Out: t.Out, CacheRead: t.Cached}
		}
	}
	if total == nil {
		return nil
	}
	return map[string]state.Usage{model: *total}
}
