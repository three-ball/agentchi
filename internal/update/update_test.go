package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		latest, cur string
		want        bool
	}{
		{"0.10.0", "0.9.1", true},
		{"v0.9.2", "0.9.1", true},
		{"0.9.1", "0.9.1", false},
		{"0.9.0", "0.9.1", false},
		{"1.0", "0.9.9", true},
		{"0.9.2", "dev", false},
		{"0.9.2", "0.9.1-3-gabc", true},
		{"nonsense", "0.9.1", false},
	} {
		if got := Newer(c.latest, c.cur); got != c.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", c.latest, c.cur, got, c.want)
		}
	}
}

func TestCheck(t *testing.T) {
	body := `{"tag_name":"v0.10.0","html_url":"https://evil.example/x","assets":[{"name":"agentchi_0.10.0_amd64.deb","browser_download_url":"https://github.com/three-ball/agentchi/releases/download/v0.10.0/agentchi_0.10.0_amd64.deb"}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("GitHub needs a User-Agent")
		}
		w.Write([]byte(body))
	}))
	defer srv.Close()
	rel, newer, err := Check(context.Background(), srv.Client(), srv.URL, "0.9.1")
	if err != nil || !newer {
		t.Fatalf("newer %v err %v", newer, err)
	}
	if rel.Version != "0.10.0" || rel.URL != PagePrefix+"tag/v0.10.0" || rel.Deb == "" {
		t.Fatalf("release %+v (a foreign page address must be replaced)", rel)
	}
	if _, newer, _ := Check(context.Background(), srv.Client(), srv.URL, "0.10.0"); newer {
		t.Fatal("up to date reported as outdated")
	}
}
