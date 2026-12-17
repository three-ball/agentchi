package notify

import (
	"testing"

	"github.com/three-ball/agentchi/internal/state"
)

func TestMessage(t *testing.T) {
	s := state.Session{ID: "1", Name: "blog-api", Host: "vps", Status: state.Need}
	title, body, ok := Message("en", s)
	if !ok || title != "Needs your attention" || body != "blog-api · vps" {
		t.Fatalf("got %q %q %v", title, body, ok)
	}
	if title, _, _ := Message("vi", s); title != "Cần bạn xác nhận" {
		t.Fatalf("vi title = %q", title)
	}
	for _, st := range []state.Status{state.Working, state.Idle} {
		s.Status = st
		if _, _, ok := Message("en", s); ok {
			t.Errorf("status %s should be quiet", st)
		}
	}
}

func TestSubscriber(t *testing.T) {
	var sent []string
	fn := Subscriber(func(title, body string) error { sent = append(sent, title+"|"+body); return nil }, "en")
	fn(state.Working, state.Session{Name: "a", Status: state.Done})
	fn(state.Done, state.Session{Name: "a", Status: state.Working})
	if len(sent) != 1 || sent[0] != "Finished|a" {
		t.Fatalf("sent = %v", sent)
	}
}

func TestTunnelMessage(t *testing.T) {
	if title, body := TunnelMessage("en", "vps", false, "refused"); title != "SSH tunnel is down" || body != "vps · refused" {
		t.Fatalf("got %q %q", title, body)
	}
	if title, body := TunnelMessage("vi", "vps", true, ""); title != "Đã nối lại SSH" || body != "vps" {
		t.Fatalf("got %q %q", title, body)
	}
}

func TestDoneShowsSummary(t *testing.T) {
	title, body, _ := Message("en", state.Session{Name: "shop", Host: "h", Status: state.Done, Summary: "Fixed the bug."})
	if title != "Finished · shop" || body != "Fixed the bug." {
		t.Errorf("got %q / %q", title, body)
	}
	title, body, _ = Message("vi", state.Session{Name: "shop", Host: "h", Status: state.Done})
	if title != "Đã hoàn tất" || body != "shop · h" {
		t.Errorf("no summary: got %q / %q", title, body)
	}
}
