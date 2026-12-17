#!/usr/bin/env python3
"""Regenerates packaging/icons from the first frame of the CC0 idle_happy sprite
(nearest-neighbour, so the pixels stay sharp). Swap in the design kit's own
app icons when they are exported; the .deb just picks up whatever is here."""
from PIL import Image
src = Image.open("frontend/assets/pet/pet_idle_happy.png").crop((0, 0, 32, 32))
for size in (48, 64, 128, 256):
    src.resize((size, size), Image.NEAREST).save(f"packaging/icons/agentchi_{size}.png")
