package focus

import (
	"sync"
	"time"
)

// Titles names sessions by the chat title Claude Desktop shows, so two chats in one folder can be told apart. It
// remembers each answer for a few seconds: the dock asks several times a second.
func Titles() func(cliID string) string {
	type hit struct {
		title string
		at    time.Time
	}
	var (
		mu    sync.Mutex
		cache = map[string]hit{}
	)
	return func(cliID string) string {
		mu.Lock()
		defer mu.Unlock()
		if h, ok := cache[cliID]; ok && time.Since(h.at) < 5*time.Second {
			return h.title
		}
		title := ""
		for _, dir := range desktopDirs() {
			if r, ok := desktopLookup(dir, cliID); ok {
				title = r.Title
				break
			}
		}
		cache[cliID] = hit{title, time.Now()}
		return title
	}
}
