package focus

import (
	"errors"
	"io"
	"log"
	"strings"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

type conn struct {
	c    *xgb.Conn
	root xproto.Window
	atom map[string]xproto.Atom
}

func dial() (*conn, error) {
	xgb.Logger = log.New(io.Discard, "", 0) // it logs a missing .Xauthority on every connection
	c, err := xgb.NewConn()
	if err != nil {
		return nil, err
	}
	return &conn{c: c, root: xproto.Setup(c).DefaultScreen(c).Root, atom: map[string]xproto.Atom{}}, nil
}

func (x *conn) a(name string) xproto.Atom {
	if a, ok := x.atom[name]; ok {
		return a
	}
	r, err := xproto.InternAtom(x.c, false, uint16(len(name)), name).Reply()
	if err != nil {
		return 0
	}
	x.atom[name] = r.Atom
	return r.Atom
}

func (x *conn) prop(w xproto.Window, name string, typ xproto.Atom) []byte {
	r, err := xproto.GetProperty(x.c, false, w, x.a(name), typ, 0, 1<<14).Reply()
	if err != nil || r == nil {
		return nil
	}
	return r.Value
}

func u32s(b []byte) []uint32 {
	out := make([]uint32, 0, len(b)/4)
	for i := 0; i+3 < len(b); i += 4 {
		out = append(out, uint32(b[i])|uint32(b[i+1])<<8|uint32(b[i+2])<<16|uint32(b[i+3])<<24)
	}
	return out
}

// windows lists the managed top-level windows with their class and title.
func (x *conn) windows() []Window {
	var out []Window
	active := u32s(x.prop(x.root, "_NET_ACTIVE_WINDOW", xproto.AtomWindow))
	for _, id := range u32s(x.prop(x.root, "_NET_CLIENT_LIST", xproto.AtomWindow)) {
		w := xproto.Window(id)
		win := Window{ID: id}
		if cls := strings.Split(strings.TrimRight(string(x.prop(w, "WM_CLASS", xproto.AtomString)), "\x00"), "\x00"); len(cls) >= 2 {
			win.Inst, win.Class = cls[0], cls[1]
		} else if len(cls) == 1 {
			win.Inst, win.Class = cls[0], cls[0]
		}
		win.Title = string(x.prop(w, "_NET_WM_NAME", x.a("UTF8_STRING")))
		if win.Title == "" {
			win.Title = string(x.prop(w, "WM_NAME", xproto.AtomString))
		}
		win.Active = len(active) > 0 && active[0] == id
		out = append(out, win)
	}
	return out
}

// raise asks the window manager to activate w, as a pager would (source 2), which window managers do not hold back
// the way they hold back a window that asks for focus on its own.
func (x *conn) raise(w uint32) error {
	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: xproto.Window(w),
		Type:   x.a("_NET_ACTIVE_WINDOW"),
		Data:   xproto.ClientMessageDataUnionData32New([]uint32{2, 0, 0, 0, 0}),
	}
	mask := xproto.EventMaskSubstructureRedirect | xproto.EventMaskSubstructureNotify
	if err := xproto.SendEventChecked(x.c, false, x.root, uint32(mask), string(ev.Bytes())).Check(); err != nil {
		return err
	}
	return nil
}

// ErrNoWindow means no window of the session was found.
var ErrNoWindow = errors.New("no window found")

// Jump shows the session t and says where: a session Claude Desktop has a record of is opened by its link (and the
// app raised); anything else gets the window Pick chooses raised.
func Jump(t Target) (Kind, error) {
	if t.Agent != "codex" {
		if id := desktopSession(desktopDir(), t.ID); id != "" {
			if err := openLink(sessionLink(id)); err != nil {
				return NotAgent, err
			}
			raiseDesktop() // the link alone may leave the window behind others
			return Desktop, nil
		}
	}
	x, err := dial()
	if err != nil {
		return NotAgent, err
	}
	defer x.c.Close()
	w, kind, ok := Pick(x.windows(), t)
	if !ok {
		return NotAgent, ErrNoWindow
	}
	return kind, x.raise(w.ID)
}

// raiseDesktop brings Claude Desktop to the front when its window can be seen; a failure is not an error, the link
// has already been handed over.
func raiseDesktop() {
	x, err := dial()
	if err != nil {
		return
	}
	defer x.c.Close()
	for _, w := range x.windows() {
		if Classify(w) == Desktop {
			_ = x.raise(w.ID)
			return
		}
	}
}
