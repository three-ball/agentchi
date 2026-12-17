# Contributing

Thanks for helping. Quick rules:

- `make test` and `make vet` must pass. Pure Go logic lives in `internal/` and needs tests.
- New agents (Codex, ...) go in as adapters that produce `state.Event`, like `internal/hook`.
- UI follows `docs/DESIGN.md`. Do not scale UI pieces or blur sprites.
- Keep the app Linux-first (X11). Wayland-only APIs need a fallback.
- Art contributions must be your own work under CC0 or a compatible licence.
