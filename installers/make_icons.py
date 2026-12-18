#!/usr/bin/env python3
# QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
# Gera os ícones do QuanticoShield: fundo BRANCO arredondado + "Q" roxo da marca, e as variações da
# bandeja com bolinha de estado (verde/amarelo/vermelho/cinza). Uso: python3 installers/make_icons.py
import math, os
from PIL import Image, ImageDraw
R = os.path.dirname(os.path.abspath(__file__)); ROOT = os.path.dirname(R)
PURPLE = (83, 0, 255, 255); HALO = (196, 190, 245, 255)
S = 2048  # área de desenho (supersample)

def mark(size):
    """O Q com a barra diagonal da marca QuanticoBit, em roxo, transparente."""
    im = Image.new("RGBA", (S, S), (0, 0, 0, 0)); d = ImageDraw.Draw(im)
    cx, cy, ro, th = S * .46, S * .47, S * .33, S * .115
    d.ellipse([cx - ro, cy - ro, cx + ro, cy + ro], outline=PURPLE, width=int(th))
    # barra diagonal, com "halo" claro para separar do anel (como no logotipo)
    x0, y0, x1, y1 = S * .17, S * .14, S * .80, S * .82
    for col, w in ((HALO, S * .175), (PURPLE, S * .135)):
        d.line([x0, y0, x1, y1], fill=col, width=int(w))
        for (x, y) in ((x0, y0), (x1, y1)):
            r = w / 2; d.ellipse([x - r, y - r, x + r, y + r], fill=col)
    # re-pinta o anel por cima da parte baixa para o halo não "comer" o círculo longe da barra
    return im

def squircle(size, bg=(255, 255, 255, 255), pad=0.0, radius=0.225):
    im = Image.new("RGBA", (S, S), (0, 0, 0, 0)); d = ImageDraw.Draw(im)
    p = S * pad; d.rounded_rectangle([p, p, S - p, S - p], radius=S * radius, fill=bg)
    return im

def icon(px, dot=None):
    base = squircle(S)
    # contorno cinza bem claro para o fundo branco não "sumir" em janelas brancas
    ring = Image.new("RGBA", (S, S), (0, 0, 0, 0)); d = ImageDraw.Draw(ring)
    d.rounded_rectangle([S * .012, S * .012, S - S * .012, S - S * .012], radius=S * .225, outline=(0, 0, 0, 38), width=int(S * .012))
    base.alpha_composite(ring)
    m = mark(px).resize((int(S * .78), int(S * .78)), Image.LANCZOS)
    base.alpha_composite(m, (int(S * .11), int(S * .11)))
    if dot:
        r = S * .20; cx = cy = S * .76
        d = ImageDraw.Draw(base)
        d.ellipse([cx - r - S * .035, cy - r - S * .035, cx + r + S * .035, cy + r + S * .035], fill=(255, 255, 255, 255))
        d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=dot)
    return base.resize((px, px), Image.LANCZOS)

STATES = {"ok": (34, 197, 94, 255), "warn": (245, 166, 35, 255), "crit": (229, 57, 53, 255), "off": (140, 146, 160, 255)}
SIZES = [16, 20, 24, 32, 40, 48, 64, 128, 256]

def save_ico(path, dot=None):
    big = icon(256, dot)
    big.save(path, sizes=[(s, s) for s in SIZES])

if __name__ == "__main__":
    os.makedirs(os.path.join(R, "icons"), exist_ok=True)
    master = icon(1024); master.save(os.path.join(R, "icons", "QuanticoShield-1024.png"))
    master.resize((256, 256), Image.LANCZOS).save(os.path.join(R, "icons", "QuanticoShield-256.png"))
    save_ico(os.path.join(R, "icons", "QuanticoShield.ico"))
    for k, c in STATES.items():
        save_ico(os.path.join(R, "icons", f"tray-{k}.ico"), c)
        icon(64, c).save(os.path.join(R, "icons", f"tray-{k}.png"))
    # macOS .icns (todos os tamanhos) e PNG usado em Linux/.deb
    master.save(os.path.join(R, "macos", "QBShield.icns"), sizes=[(16, 16), (32, 32), (64, 64), (128, 128), (256, 256), (512, 512), (1024, 1024)])
    master.resize((256, 256), Image.LANCZOS).save(os.path.join(R, "macos", "QBShield.png"))
    # interface web (barra lateral e favicon)
    st = os.path.join(ROOT, "internal", "web", "static")
    master.resize((256, 256), Image.LANCZOS).save(os.path.join(st, "icon.png"))
    master.resize((64, 64), Image.LANCZOS).save(os.path.join(st, "favicon.png"))
    print("ícones gerados")
