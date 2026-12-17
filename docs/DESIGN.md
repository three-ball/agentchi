# Design

The single source of truth for the pet and UI kit is the pinned design artifact
("Agentchi UI design", board "Mochi: nguon chuan"). Any new screen must follow it first.

Key rules (also in `docs/design-source/MOCHI-README.md`):

- Pet sprites are 32x32 px frames, anchored bottom-centre, shown at 3x (96 px) with nearest-neighbour scaling.
- UI pieces (panel, toast, buttons, badges) are used at 1x, never scaled or blurred.
- Shadow and status badge are drawn by code, not baked into the sprite.
- Pet state priority: need > error > working > done > sleep.
- Chains: done -> idle_happy -> sleep, error -> error_hold, wake leads into the new state, poke returns to the previous one.
- Font: Mochi Grid (OFL), 14 px / 20 px, Unicode NFC.

Art is CC0 and the font is OFL, see `frontend/assets/`.
