# Roadmap

- [x] Spike: transparent, frameless, always-on-top pet window, driven by local hook events
- [x] Session list panel and toast notifications
- [x] Desktop notifications when a session needs you, finishes or fails
- [x] Remember window position
- [x] Keep the window on screen when the pet sits near an edge (flip the panel and toasts, per monitor)
- [x] Click-through for the empty part of the window (X11 input shape)
- [x] SSH reverse tunnel owned by Agentchi, one-command hook installer for remote servers
- [x] Tunnel status in the panel, toast and notification when a tunnel drops or recovers
- [x] First .deb release (nfpm-free: dpkg-deb script + GitHub release workflow)
- [x] Tray icon with the 5 state icons
- [x] v0.3.0: Allow / Deny from the dock (PermissionRequest hook, blocking, with Claude's suggested options), last-message peek
- [ ] v2: quick replies, Codex adapter, GNOME Wayland support
- [x] Tunnel hardening: stop ssh on quit/signal, clear a stale remote sshd, skip duplicate hosts
