#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): estante de arquivo
histórico com caixas etiquetadas e lupa; o GIF faz a lupa deslizar sobre
as caixas enquanto a linha do tempo se desenha. Dados reais da demo."""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
W, H = 820, 460
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
SERIF_B = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"


def fonte(tam, bold=False):
    try:
        return ImageFont.truetype(SERIF_B if bold else SERIF, tam)
    except OSError:
        return ImageFont.load_default()


CAIXAS = [
    ("H-003 · 1958", "Mapa das primeiras ruas", "CRÍTICO", (166, 58, 46)),
    ("H-001 · 1962", "Ata de fundação", "FRÁGIL", (194, 109, 45)),
    ("H-002 · 1965", "Foto da praça", "REGULAR", (138, 100, 32)),
    ("H-008 · 1974", "Livro de receitas", "FRÁGIL", (194, 109, 45)),
    ("H-007 · 2000", "Moeda do centenário", "BOM", (78, 122, 58)),
    ("H-004 · 2019", "Depoimento gravado", "BOM", (78, 122, 58)),
]
ANOS = [1958, 1962, 1965, 1974, 1987, 2000, 2012, 2019]


def cena(t):
    img = Image.new("RGB", (W, H), (59, 42, 28))
    d = ImageDraw.Draw(img)
    for x in range(0, W, 122):
        d.line([x, 0, x, H], fill=(51, 36, 22), width=4)
    d.rectangle([36, 24, 784, 92], fill=(243, 234, 216), outline=(138, 109, 75), width=3)
    d.text((410, 48), "ARQUIVO HISTÓRICO", font=fonte(27, True), fill=(74, 52, 33), anchor="mm")
    d.text((410, 76), "ARA 597 · História & Patrimônio · 8 itens · 1958–2019", font=fonte(14), fill=(122, 92, 62), anchor="mm")
    # estante com caixas
    d.rectangle([36, 108, 784, 330], fill=(90, 64, 48), outline=(46, 31, 18), width=6)
    for i, (cod, tit, estado, cor) in enumerate(CAIXAS):
        x = 56 + (i % 3) * 242
        y = 126 + (i // 3) * 104
        d.rectangle([x, y, x + 222, y + 88], fill=(200, 160, 106), outline=(138, 109, 75), width=2)
        d.rectangle([x + 78, y, x + 144, y + 16], fill=(240, 225, 180))
        d.rectangle([x + 18, y + 26, x + 204, y + 66], fill=(253, 246, 227), outline=(169, 141, 95))
        d.text((x + 26, y + 32), cod, font=fonte(12, True), fill=(166, 58, 46))
        d.text((x + 26, y + 48), tit, font=fonte(14), fill=(74, 52, 33))
        d.text((x + 204, y + 80), estado, font=fonte(11, True), fill=cor, anchor="rm")
    # lupa deslizando
    lx = int(120 + t * 560)
    ly = 210
    lupa = Image.new("RGBA", (170, 170), (0, 0, 0, 0))
    ld = ImageDraw.Draw(lupa)
    ld.ellipse([8, 8, 122, 122], fill=(210, 225, 235, 70), outline=(107, 78, 51, 255), width=11)
    ld.line([108, 108, 160, 160], fill=(107, 78, 51, 255), width=16)
    img.paste(lupa, (lx - 65, ly - 65), lupa)
    d = ImageDraw.Draw(img)
    # linha do tempo
    d.rectangle([36, 344, 784, 436], fill=(253, 246, 227), outline=(138, 109, 75), width=2)
    d.text((54, 356), "Linha do tempo", font=fonte(16, True), fill=(74, 52, 33))
    x0, x1, y = 70, 750, 404
    d.line([x0, y, x1, y], fill=(138, 109, 75), width=3)
    for i, ano in enumerate(ANOS):
        if i / max(1, len(ANOS) - 1) > t + 0.001:
            continue
        x = x0 + int((ano - 1958) / 61 * (x1 - x0))
        d.ellipse([x - 7, y - 7, x + 7, y + 7], fill=(160, 82, 45), outline=(253, 246, 227), width=2)
        d.text((x, y - 24), str(ano), font=fonte(12, True), fill=(74, 52, 33), anchor="mm")
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    cena(1.0).save(os.path.join(ROOT, "assets", "print.png"))
    quadros = [cena(i / 11) for i in range(12)]
    quadros[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets gerados: print.png, demo.gif (12 quadros)")


if __name__ == "__main__":
    main()
