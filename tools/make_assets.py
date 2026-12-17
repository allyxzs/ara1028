#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif (PIL, offline, deterministic)."""
import math, os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
TITLE = 'ARA 1028 · Soil Guardian'
SUB = 'A terrace watch for your soil: four risks on traffic lights, prevention before damage.'
ACCENT = '#ff7a3c'
ACCENT2 = '#ffb03c'
HERO = 'matrix'
LABELS = ['Erosion', 'Salinization', 'Compaction', 'Contamination']
VALUES = [72, 48, 61, 33]

def font(size, bold=True):
    names = ["DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"]
    for n in names:
        p = "/usr/share/fonts/truetype/dejavu/" + n
        if os.path.exists(p):
            return ImageFont.truetype(p, size)
    return ImageFont.load_default()

def hx(c):
    return tuple(int(c[i:i+2], 16) for i in (1, 3, 5))

def base(w, h):
    img = Image.new("RGB", (w, h), (9, 13, 18))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(h):
        t = y / h
        d.line([(0, y), (w, y)], fill=(int(9 + 10*t), int(13 + 12*t), int(18 + 14*t)))
    a = hx(ACCENT)
    d.ellipse([w*0.62, -h*0.45, w*1.25, h*0.35], fill=a + (38,))
    d.ellipse([-w*0.25, h*0.55, w*0.35, h*1.3], fill=hx(ACCENT2) + (26,))
    return img, d

def pill(d, x, y, text, fill, fg=(10, 14, 18)):
    f = font(19)
    tw = d.textlength(text, font=f)
    d.rounded_rectangle([x, y, x + tw + 34, y + 38], 19, fill=fill)
    d.text((x + 17, y + 8), text, font=f, fill=fg)
    return x + tw + 46

def card(d, box, r=22):
    d.rounded_rectangle(box, r, fill=(255, 255, 255, 16), outline=(255, 255, 255, 42), width=1)

def hero(d, box, phase=1.0):
    x0, y0, x1, y1 = box
    a, a2 = hx(ACCENT), hx(ACCENT2)
    if HERO == "matrix":
        cw, ch = (x1-x0-18)/2, (y1-y0-18)/2
        cols = [(255, 176, 66), (255, 92, 72), (120, 220, 130), (255, 176, 66)]
        for i in range(4):
            cx, cy = x0 + (i % 2)*(cw+18), y0 + (i//2)*(ch+18)
            card(d, [cx, cy, cx+cw, cy+ch])
            d.ellipse([cx+24, cy+24, cx+74, cy+74], fill=cols[i])
            d.text((cx+92, cy+30), LABELS[i], font=font(25), fill=(238, 244, 248))
            d.text((cx+92, cy+66), str(int(VALUES[i]*phase)), font=font(44), fill=cols[i])
            d.rounded_rectangle([cx+24, cy+ch-42, cx+cw-24, cy+ch-26], 8, fill=(255,255,255,30))
            d.rounded_rectangle([cx+24, cy+ch-42, cx+24+max(18,(cw-48)*VALUES[i]/100*phase), cy+ch-26], 8, fill=cols[i])
    elif HERO == "curve":
        card(d, box)
        for i in range(5):
            gx = x0 + 50 + i*(x1-x0-100)/4
            d.line([(gx, y0+36), (gx, y1-52)], fill=(255,255,255,26))
            gy = y0 + 36 + i*(y1-y0-88)/4
            d.line([(x0+50, gy), (x1-50, gy)], fill=(255,255,255,26))
        series = [(a, [0.25,0.34,0.46,0.60,0.76,0.92]), (a2, [0.25,0.30,0.34,0.37,0.40,0.43]),
                  ((255,120,90), [0.25,0.23,0.20,0.17,0.15,0.12])]
        for col, pts in series:
            xy = [(x0+50+i*(x1-x0-100)/5, y1-52-p*(y1-y0-100)) for i, p in enumerate(pts)]
            n = max(2, int(len(xy)*phase)) if phase < 1 else len(xy)
            d.line(xy[:n], fill=col, width=6, joint="curve")
            for px, py in xy[:n]:
                d.ellipse([px-7, py-7, px+7, py+7], fill=col)
        for i, lab in enumerate(LABELS[:3]):
            d.text((x0+56+i*190, y0+16), lab, font=font(21), fill=series[i][0])
    elif HERO == "cards":
        cw = (x1-x0-36)/3
        for i in range(3):
            cx = x0 + i*(cw+18)
            card(d, [cx, y0, cx+cw, y1])
            d.ellipse([cx+cw/2-52, y0+30, cx+cw/2+52, y0+134], outline=a if i != 1 else a2, width=7)
            d.text((cx+cw/2, y0+82), VALUES[i], font=font(38), fill=(240,248,244), anchor="mm")
            d.text((cx+cw/2, y0+168), LABELS[i], font=font(23), fill=(200,216,208), anchor="mm")
            for j in range(4):
                bw = max(18, (cw-70) * (0.45 + 0.13*((i+j) % 4)) * phase)
                d.rounded_rectangle([cx+35, y0+196+j*27, cx+35+bw, y0+210+j*27], 7,
                                    fill=a if j % 2 == 0 else a2)
    elif HERO == "trail":
        card(d, box)
        pts = [(x0+90, y1-70), (x0+230, y1-170), (x0+150, y0+150), (x0+330, y0+110), (x1-110, y0+70)]
        for i in range(len(pts)-1):
            for t in [k/14 for k in range(15)]:
                px = pts[i][0] + (pts[i+1][0]-pts[i][0])*t
                py = pts[i][1] + (pts[i+1][1]-pts[i][1])*t
                d.ellipse([px-4, py-4, px+4, py+4], fill=a + (170,))
        upto = max(1, int(len(pts)*phase)) if phase < 1 else len(pts)
        for i, (px, py) in enumerate(pts[:upto]):
            d.ellipse([px-30, py-30, px+30, py+30], fill=a if i % 2 == 0 else a2)
            d.text((px, py), str(i+1), font=font(30), fill=(8,14,16), anchor="mm")
            d.text((px+44, py-14), LABELS[i], font=font(23), fill=(238,246,244))

def make_print():
    img, d = base(1200, 750)
    a = hx(ACCENT)
    d.rounded_rectangle([48, 40, 108, 100], 16, fill=a)
    d.text((78, 70), TITLE.split()[1], font=font(30), fill=(10,14,18), anchor="mm")
    d.text((128, 42), TITLE, font=font(42), fill=(242,247,250))
    d.text((130, 94), SUB, font=font(23, False), fill=(168,182,194))
    x = 830
    for lab, on in [("EN", True), ("PT", False), ("ES", False)]:
        x = pill(d, x, 48, lab, a if on else (255,255,255,28), (10,14,18) if on else (220,230,238))
    hero(d, [48, 150, 790, 560])
    card(d, [822, 150, 1152, 560])
    d.text((852, 178), "127.0.0.1", font=font(26), fill=a)
    for i in range(6):
        y = 232 + i*52
        d.rounded_rectangle([852, y, 1122, y+16], 8, fill=(255,255,255,26))
        d.rounded_rectangle([852, y, 852 + 270*(0.35+0.1*((i*37) % 6)), y+16], 8,
                            fill=a if i % 2 == 0 else hx(ACCENT2))
    x = 48
    for lab in ["Local", "Private", "EN · PT · ES", "Offline demo"]:
        x = pill(d, x, 600, lab, (255,255,255,24), (226,236,242))
    d.text((48, 682), "Deterministic demo data — fictional, fixed reference date.", font=font(21, False), fill=(150,166,178))
    img.save(os.path.join(ROOT, "assets", "print.png"))

def make_gif():
    frames = []
    for k in range(16):
        img, d = base(800, 500)
        d.text((36, 30), TITLE, font=font(34), fill=(242,247,250))
        d.text((38, 76), SUB, font=font(19, False), fill=(168,182,194))
        phase = 0.15 + 0.85*(k/15)
        hero(d, [36, 124, 764, 420], phase)
        d.rounded_rectangle([36, 448, 764, 464], 8, fill=(255,255,255,28))
        d.rounded_rectangle([36, 448, 36+728*phase, 464], 8, fill=hx(ACCENT))
        frames.append(img)
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=110, loop=0)

if __name__ == "__main__":
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    make_print()
    make_gif()
    print("assets/print.png + assets/demo.gif")
