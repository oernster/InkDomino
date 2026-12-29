"""Makes what the ivory and the walnut tiles and the tables are made of, from numbers alone.

    python -m pip install numpy pillow
    python tools/looks.py

The pictures are written to internal/ui/look/art. The app cuts the tiles from them and draws all else itself.
"""

from pathlib import Path

import numpy as np
from PIL import Image

OUT = Path(__file__).resolve().parents[1] / "internal/ui/look/art"
SHEET = (900, 900)
TABLE = (1540, 1300)  # as large as the largest board
QUALITY = 90


def smooth(rng, h, w, sy, sx):
    """soft noise, longer in one direction than the other"""
    small = rng.random((max(3, h // sy), max(3, w // sx)))
    im = Image.fromarray((small * 255).astype("uint8")).resize((w, h), Image.BICUBIC)
    return np.asarray(im, float) / 255


def wood(size, dark, light, seed, rings):
    w, h = size
    rng = np.random.default_rng(seed)
    y = np.linspace(0, h / 420, h)[:, None]
    bend = smooth(rng, h, w, 160, 700) * 1.1 + smooth(rng, h, w, 60, 420) * 0.25
    ring = (np.sin((y + bend) * rings * 2) + 1) / 2
    fine = smooth(rng, h, w, 2, 130)
    pore = (smooth(rng, h, w, 2, 34) > 0.74) * 0.22
    broad = 0.25 * (smooth(rng, h, w, 200, 500) - 0.5)
    v = 0.25 + 0.42 * ring**1.5 + 0.42 * (fine - 0.5) - pore + broad
    v = np.clip(v, 0, 1)[..., None]
    a, b = np.array(dark, float), np.array(light, float)
    return a + (b - a) * v


def ivory():
    w, h = SHEET
    rng = np.random.default_rng(12)
    base = np.full((h, w, 3), (243, 229, 190), float)
    base -= np.array((16, 26, 48)) * smooth(rng, h, w, 90, 240)[..., None]
    line = np.clip(smooth(rng, h, w, 5, 210) - 0.62, 0, 1)[..., None]
    return base - np.array((26, 40, 66)) * line


def felt():
    w, h = TABLE
    rng = np.random.default_rng(3)
    base = np.full((h, w, 3), (16, 96, 66), float)
    base += 16 * (smooth(rng, h, w, 3, 3)[..., None] - 0.5)
    return base + 12 * (smooth(rng, h, w, 240, 300)[..., None] - 0.5)


if __name__ == "__main__":
    OUT.mkdir(parents=True, exist_ok=True)
    for name, made in {
        "ivory": ivory(),
        "walnut": wood(SHEET, (58, 28, 14), (122, 68, 38), 21, 6),
        "ebony": wood(SHEET, (26, 12, 7), (62, 32, 20), 5, 6),
        "rim": wood(SHEET, (62, 28, 14), (136, 74, 40), 3, 7),
        "felt": felt(),
        "wood": wood(TABLE, (38, 18, 10), (92, 50, 28), 8, 5),
    }.items():
        im = Image.fromarray(np.clip(made, 0, 255).astype("uint8"))
        im.save(OUT / f"{name}.jpg", quality=QUALITY)
