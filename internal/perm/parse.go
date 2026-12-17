package perm

import (
	"encoding/json"
	"errors"
	"io"
	"sort"
	"strings"
	"unicode/utf8"
)

type rule struct {
	ToolName    string `json:"toolName"`
	RuleContent string `json:"ruleContent"`
}

type suggestion struct {
	Type        string   `json:"type"`
	Rules       []rule   `json:"rules"`
	Behavior    string   `json:"behavior"`
	Mode        string   `json:"mode"`
	Directories []string `json:"directories"`
}

// Parsed is a PermissionRequest hook payload.
type Parsed struct {
	SessionID string
	CWD       string
	Request   Request
}

// Parse reads the JSON Claude Code sends to a PermissionRequest hook. host is the machine the hook ran on.
func Parse(r io.Reader, host, agent string) (Parsed, error) {
	var p struct {
		SessionID   string            `json:"session_id"`
		Hook        string            `json:"hook_event_name"`
		CWD         string            `json:"cwd"`
		ToolName    string            `json:"tool_name"`
		ToolInput   json.RawMessage   `json:"tool_input"`
		Suggestions []json.RawMessage `json:"permission_suggestions"`
	}
	if err := json.NewDecoder(io.LimitReader(r, 1<<20)).Decode(&p); err != nil {
		return Parsed{}, err
	}
	if p.SessionID == "" || p.ToolName == "" {
		return Parsed{}, errors.New("missing session_id or tool_name")
	}
	req := Request{Kind: "permission", Agent: agent, Host: host, SessionID: p.SessionID, Tool: p.ToolName, Hook: p.Hook, Input: p.ToolInput}
	if i := strings.LastIndex(strings.TrimRight(p.CWD, "/"), "/"); i >= 0 {
		req.Name = strings.TrimRight(p.CWD, "/")[i+1:]
	}
	if p.ToolName == "AskUserQuestion" {
		req.Kind, req.Questions = "question", questions(p.ToolInput)
		if len(req.Questions) == 0 {
			return Parsed{}, errors.New("AskUserQuestion without questions")
		}
		return Parsed{SessionID: p.SessionID, CWD: p.CWD, Request: req}, nil
	}
	req.Summary, req.Detail = describe(p.ToolInput)
	for _, raw := range p.Suggestions {
		var s suggestion
		if json.Unmarshal(raw, &s) != nil {
			continue
		}
		if s.Behavior == "deny" || s.Behavior == "ask" { // the buttons are for allowing; Allow/Deny cover the rest
			continue
		}
		req.Suggestions = append(req.Suggestions, Suggestion{Type: s.Type, Text: suggestionText(s), Behavior: s.Behavior, Raw: raw})
	}
	return Parsed{SessionID: p.SessionID, CWD: p.CWD, Request: req}, nil
}

// questions reads the AskUserQuestion tool_input; text is cut to what the card can show.
func questions(raw json.RawMessage) []Question {
	var in struct {
		Questions []struct {
			Question string `json:"question"`
			Header   string `json:"header"`
			Options  []struct {
				Label       string `json:"label"`
				Description string `json:"description"`
			} `json:"options"`
			MultiSelect bool `json:"multiSelect"`
		} `json:"questions"`
	}
	if json.Unmarshal(raw, &in) != nil {
		return nil
	}
	var out []Question
	for _, q := range in.Questions {
		if q.Question == "" {
			continue
		}
		// shortcut: Question text is the answers' key, so it is kept whole; only the display copy of options is clipped.
		x := Question{Question: q.Question, Header: clip(q.Header, 24), Multi: q.MultiSelect}
		for _, o := range q.Options {
			x.Options = append(x.Options, Option{Label: o.Label, Description: clip(o.Description, 120)})
		}
		out = append(out, x)
	}
	return out
}

func suggestionText(s suggestion) string {
	switch s.Type {
	case "setMode":
		return s.Mode
	case "addDirectories":
		return clip(strings.Join(s.Directories, ", "), 80)
	}
	var parts []string
	for _, r := range s.Rules {
		t := r.ToolName
		if r.RuleContent != "" {
			t += "(" + r.RuleContent + ")"
		}
		parts = append(parts, t)
	}
	return clip(strings.Join(parts, ", "), 80)
}

// describe turns tool_input into a one-line summary and a longer detail text.
func describe(raw json.RawMessage) (summary, detail string) {
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil || len(m) == 0 {
		return "", ""
	}
	for _, k := range []string{"command", "file_path", "path", "url", "pattern", "query", "description"} {
		if s, ok := m[k].(string); ok && s != "" {
			return clip(oneLine(s), 160), clip(s, 800)
		}
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	b, _ := json.Marshal(m)
	return clip(oneLine(string(b)), 160), clip(string(b), 800)
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func clip(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n-1]) + "…"
}
