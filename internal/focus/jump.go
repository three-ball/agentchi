package focus

import "errors"

// backend lists and raises the windows of one window system (X11, Win32).
type backend interface {
	windows() []Window
	raise(id uint32) error
	close()
}

// ErrNoWindow means no window of the session was found.
var ErrNoWindow = errors.New("no window found")

// Jump shows the session t and says where: a session Claude Desktop has a record of is opened by its link (and the
// app raised); anything else gets the window Pick chooses raised.
func Jump(t Target) (Kind, error) {
	if t.Agent != "codex" {
		for _, dir := range desktopDirs() {
			if id := desktopSession(dir, t.ID); id != "" {
				if err := openLink(sessionLink(id)); err != nil {
					return NotAgent, err
				}
				raiseDesktop() // the link alone may leave the window behind others
				return Desktop, nil
			}
		}
	}
	x, err := dialDesktop()
	if err != nil {
		return NotAgent, err
	}
	defer x.close()
	w, kind, ok := Pick(x.windows(), t)
	if !ok {
		return NotAgent, ErrNoWindow
	}
	return kind, x.raise(w.ID)
}

// raiseDesktop brings Claude Desktop to the front when its window can be seen; a failure is not an error, the link
// has already been handed over.
func raiseDesktop() {
	x, err := dialDesktop()
	if err != nil {
		return
	}
	defer x.close()
	for _, w := range x.windows() {
		if Classify(w) == Desktop && !isCodexApp(w) {
			_ = x.raise(w.ID)
			return
		}
	}
}
