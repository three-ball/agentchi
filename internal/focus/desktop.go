package focus

import (
	"encoding/json"
	"github.com/three-ball/agentchi/internal/proc"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

// Claude Desktop keeps one record per Code session, local and SSH alike, in
// ~/.config/Claude/claude-code-sessions/<account>/<org>/local_<uuid>.json, and its claude://code/continue link opens a
// record by that id. Neither is a documented interface: when the record or the link is missing, the app is only raised.

var localID = regexp.MustCompile(`^local_[A-Za-z0-9-]{1,64}$`)

type desktopRecord struct {
	SessionID      string   `json:"sessionId"`
	CLISessionID   string   `json:"cliSessionId"`
	PriorCLI       []string `json:"priorCliSessionIds"`
	Archived       bool     `json:"isArchived"`
	LastActivityAt float64  `json:"lastActivityAt"`
	Title          string   `json:"title"`
}

// desktopDir is where Claude Desktop keeps its session records.
func desktopDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "Claude", "claude-code-sessions")
}

// desktopSession returns Desktop's id of the session the hooks know as cliID, or "". Archived sessions are skipped:
// the app answers a link to one with its new-session page. A record whose current id matches beats one that only
// used to have it; among equals the most recently active wins.
func desktopSession(dir, cliID string) string {
	r, _ := desktopLookup(dir, cliID)
	return r.SessionID
}

// desktopLookup is desktopSession with the whole record.
func desktopLookup(dir, cliID string) (desktopRecord, bool) {
	if dir == "" || cliID == "" {
		return desktopRecord{}, false
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*", "*", "local_*.json"))
	var (
		best    desktopRecord
		current bool
	)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var r desktopRecord
		if json.Unmarshal(b, &r) != nil && r.SessionID == "" { // a field of another type does not hide the ids
			continue
		}
		cur := r.CLISessionID == cliID
		if r.Archived || !localID.MatchString(r.SessionID) || (!cur && !slices.Contains(r.PriorCLI, cliID)) {
			continue
		}
		if best.SessionID == "" || (cur && !current) || (cur == current && r.LastActivityAt > best.LastActivityAt) {
			best, current = r, cur
		}
	}
	return best, best.SessionID != ""
}

// sessionLink is the address that makes Claude Desktop show the session id (a local_... id).
func sessionLink(id string) string {
	return "claude://code/continue?session=" + url.QueryEscape(id)
}

func openLink(link string) error {
	cmd := proc.OpenURL(link)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
