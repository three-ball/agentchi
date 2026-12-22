package focus

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDesktopSession(t *testing.T) {
	dir := t.TempDir()
	org := filepath.Join(dir, "account", "org")
	if err := os.MkdirAll(org, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"local_a": `{"sessionId":"local_a","cliSessionId":"one","lastActivityAt":1}`,
		"local_b": `{"sessionId":"local_b","cliSessionId":"two","priorCliSessionIds":["one"],"lastActivityAt":9}`,
		"local_c": `{"sessionId":"local_c","cliSessionId":"gone","isArchived":true}`,
		"local_d": `{"sessionId":"local_d","cliSessionId":"odd","lastActivityAt":"2026-12-22T00:00:00Z"}`,
		"local_e": `not json`,
		"local_f": `{"sessionId":"local_f&x=1","cliSessionId":"bad"}`,
	} {
		if err := os.WriteFile(filepath.Join(org, name+".json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for cli, want := range map[string]string{
		"one": "local_a", // the current id beats a newer record that only used to have it
		"two": "local_b", "gone": "", "odd": "local_d", "bad": "", "nobody": "", "": "",
	} {
		if got := desktopSession(dir, cli); got != want {
			t.Errorf("desktopSession(%q) = %q, want %q", cli, got, want)
		}
	}
	if got := sessionLink("local_a"); got != "claude://code/continue?session=local_a" {
		t.Errorf("link %q", got)
	}
}
