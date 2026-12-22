// Package notify sends desktop notifications when a session needs attention.
package notify

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/three-ball/agentchi/internal/state"
	"github.com/three-ball/agentchi/internal/sysload"
)

// Sender delivers one notification.
type Sender func(title, body string) error

// NotifySend uses the freedesktop `notify-send` tool (libnotify-bin).
func NotifySend(title, body string) error {
	path, err := exec.LookPath("notify-send")
	if err != nil {
		return err
	}
	return exec.Command(path, "-a", "Agentchi", "-t", "6000", title, body).Run()
}

// Lang picks "vi" or "en": AGENTCHI_LANG wins, then LANG.
func Lang() string {
	for _, v := range []string{os.Getenv("AGENTCHI_LANG"), os.Getenv("LANG")} {
		if v != "" {
			if strings.HasPrefix(strings.ToLower(v), "vi") {
				return "vi"
			}
			return "en"
		}
	}
	return "en"
}

// Message builds the notification text. ok is false for states that should stay quiet.
func Message(lang string, s state.Session) (title, body string, ok bool) {
	name := s.Name
	if name == "" {
		name = s.ID
	}
	body = name
	if s.Host != "" {
		body += " · " + s.Host
	}
	vi := lang == "vi"
	switch s.Status {
	case state.Need:
		if vi {
			return "Cần bạn xác nhận", body, true
		}
		return "Needs your attention", body, true
	case state.Done:
		title = "Finished"
		if vi {
			title = "Đã hoàn tất"
		}
		if s.Reminded != "" && s.RemindSeq > 0 { // the user asked to be reminded of something when it finishes
			note := s.Reminded
			if vi {
				note = "Ghi chú: " + note
			} else {
				note = "Note: " + note
			}
			if s.Summary != "" {
				note = s.Summary + "\n" + note
			}
			return title + " · " + name, note, true
		}
		if s.Summary != "" { // what Claude said, with the session name moved to the title
			return title + " · " + name, s.Summary, true
		}
		return title, body, true
	case state.Error:
		if vi {
			return "Gặp lỗi", body, true
		}
		return "Hit an error", body, true
	}
	return "", "", false
}

// Subscriber returns a state.Store.OnChange callback that sends notifications.
func Subscriber(send Sender, lang string) func(prev state.Status, s state.Session) {
	return func(_ state.Status, s state.Session) {
		if title, body, ok := Message(lang, s); ok {
			_ = send(title, body)
		}
	}
}

// TunnelMessage builds the text for an SSH tunnel outage (up=false) or recovery.
func TunnelMessage(lang, host string, up bool, lastErr string) (title, body string) {
	vi := lang == "vi"
	switch {
	case up && vi:
		return "Đã nối lại SSH", host
	case up:
		return "SSH tunnel is back", host
	case vi:
		return "Mất kết nối SSH", strings.TrimSpace(host + " · " + lastErr)
	}
	return "SSH tunnel is down", strings.TrimSpace(host + " · " + lastErr)
}

// LoadMessage builds the text for an overloaded machine ("ram" or "cpu") and the program that uses the most.
func LoadMessage(lang string, st sysload.Status) (title, body string) {
	vi := lang == "vi"
	what := "RAM"
	use := fmt.Sprintf("%.1f GB", st.Value/1024)
	if st.Value < 1024 {
		use = fmt.Sprintf("%.0f MB", st.Value)
	}
	if st.Kind == "cpu" {
		what, use = "CPU", fmt.Sprintf("%.0f%%", st.Value)
	}
	switch {
	case vi:
		title = fmt.Sprintf("%s đầy %d%%", what, st.Pct)
	default:
		title = fmt.Sprintf("%s at %d%%", what, st.Pct)
	}
	if st.Proc != "" {
		body = st.Proc + " · " + use
	}
	return title, body
}

// UpdateMessage is the notification that answers "Check for updates": newer, failed, or up to date.
func UpdateMessage(lang, current string, newer, failed bool) (title, body string) {
	vi := lang == "vi"
	switch {
	case failed && vi:
		return "Agentchi", "Không kiểm tra được bản mới. Thử lại sau."
	case failed:
		return "Agentchi", "Could not check for a new version. Try again later."
	case newer && vi:
		return "Agentchi có bản mới", ""
	case newer:
		return "New Agentchi version", ""
	case vi:
		return "Agentchi", "Bạn đang dùng bản mới nhất: " + current
	}
	return "Agentchi", "You are on the latest version: " + current
}
