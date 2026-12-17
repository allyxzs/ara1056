#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic)."""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
AMBER = (255, 179, 64)
ORANGE = (255, 138, 61)


def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else \
        "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    if os.path.exists(p):
        return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (18, 14, 8))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(int(18 + 14 * y / H), int(14 + 9 * y / H), int(8 + 4 * y / H)))
    d.ellipse([-200, -240, 440, 300], fill=AMBER + (52,))
    d.ellipse([840, 440, 1380, 920], fill=ORANGE + (42,))
    # top bar + language pills
    d.rounded_rectangle([48, 36, 560, 92], 28, fill=(255, 255, 255, 18), outline=AMBER + (110,))
    d.text((72, 50), "ARA 1056 · Recycling Guide", font=font(26, True), fill=(255, 244, 224))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 36, x + 60, 92], 28, fill=AMBER if i == 0 else (255, 255, 255, 20))
        d.text((x + 16, 52), lab, font=font(20, True), fill=(42, 24, 2) if i == 0 else (243, 226, 199))
    d.text((52, 116), "Where do I throw this?", font=font(40, True), fill=(255, 244, 224))
    # kiosk search bar (hero): typed query grows with t
    d.rounded_rectangle([48, 180, 1152, 300], 34, fill=(255, 255, 255, 16), outline=AMBER + (150,), width=2)
    d.rounded_rectangle([76, 208, 850, 272], 32, fill=(28, 21, 10, 255), outline=AMBER, width=3)
    query = "caixa de pizza"
    shown = query[: max(3, int(len(query) * (0.25 + 0.75 * t)))]
    d.text((104, 222), shown, font=font(30, True), fill=(255, 244, 224))
    if t < 0.95:
        cx = 104 + d.textlength(shown, font=font(30, True)) + 4
        d.line([(cx, 224), (cx, 256)], fill=AMBER, width=4)
    d.rounded_rectangle([874, 208, 1124, 272], 32, fill=AMBER)
    d.text((906, 226), "Find destination", font=font(20, True), fill=(42, 24, 2))
    # answer card appears
    if t > 0.35:
        a = min(1.0, (t - 0.35) / 0.3)
        d.rounded_rectangle([48, 326, 1152, 512], 30, fill=(0, 0, 0, int(90 * a)), outline=(255, 255, 255, int(60 * a)))
        d.rounded_rectangle([48, 326, 62, 512], 7, fill=(163, 230, 53, int(255 * a)))
        d.text((92, 348), "COMPOST", font=font(52, True), fill=(163, 230, 53, int(255 * a)))
        d.text((94, 414), "Greasy pizza box · Soiled cardboard", font=font(24), fill=(243, 226, 199, int(255 * a)))
        d.text((94, 452), "Tear off the clean lid to recycle; compost the greasy part.",
               font=font(22), fill=(232, 211, 174, int(255 * a)))
    # five destination bins
    bins = [("RECYCLE", (52, 211, 153), "5"), ("SPECIAL", (248, 113, 113), "8"),
            ("COMPOST", (163, 230, 53), "5"), ("TRASH", (203, 213, 225), "4"),
            ("REUSE", AMBER, "3")]
    for i, (lab, col, n) in enumerate(bins):
        x = 48 + i * 224
        d.rounded_rectangle([x, 544, x + 204, 700], 26, fill=(255, 255, 255, 16),
                            outline=col + (200,) if lab == "COMPOST" else (255, 255, 255, 45),
                            width=3 if lab == "COMPOST" else 1)
        d.rounded_rectangle([x + 20, 566, x + 184, 580], 7, fill=col)
        d.text((x + 22, 594), n, font=font(46, True), fill=(255, 255, 255))
        d.text((x + 22, 652), lab, font=font(20, True), fill=(216, 185, 138))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.85).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=150, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
