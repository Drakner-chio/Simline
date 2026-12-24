"""Renders the logo: docs/logo/simline.png (Unraid) and addon/Simline/media/Logo.tga (in game). Needs rsvg-convert, Pillow."""
import io
import pathlib
import subprocess

from PIL import Image

here = pathlib.Path(__file__).parent
png = subprocess.run(["rsvg-convert", "-w", "512", "-h", "512", here / "simline.svg"], check=True, capture_output=True).stdout
(here / "simline.png").write_bytes(png)
Image.open(io.BytesIO(png)).convert("RGBA").resize((64, 64), Image.LANCZOS).save(here.parents[1] / "addon/Simline/media/Logo.tga")
