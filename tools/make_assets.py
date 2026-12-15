#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 816.

Desenha a mesa de colagem com os dados reais da demo: polaroid da peça
4:5 do Ateliê Aurora, paleta, selo de contraste e post-its da semana.
O GIF anima a polaroid balançando e a fita adesiva assentando.
"""
from PIL import Image, ImageDraw, ImageFont
import math, os

W, H = 820, 460
RAIZ = os.path.join(os.path.dirname(__file__), "..")
PALETA = [(23, 63, 53), (244, 233, 216), (231, 111, 81), (242, 193, 78), (42, 157, 143)]
POSTITS = [(247, 224, 139), (246, 198, 165), (191, 227, 208), (249, 213, 229),
           (207, 224, 244), (247, 224, 139), (230, 215, 242)]
SEMANA = [("seg", "12:15", "1:1"), ("ter", "20:00", "4:5"), ("qua", "18:45", "9:16"),
          ("qui", "20:00", "1:1"), ("sex", "07:30", "4:5"), ("sab", "18:45", "9:16"),
          ("dom", "18:45", "1:1")]


def fonte(tamanho, negrito=False):
    nomes = ["DejaVuSerif-Bold.ttf" if negrito else "DejaVuSerif.ttf",
             "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"]
    for nome in nomes:
        for base in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
            try:
                return ImageFont.truetype(base + nome, tamanho)
            except OSError:
                pass
    return ImageFont.load_default()


def fita(d, cx, cy, larg=110, ang=-6):
    camada = Image.new("RGBA", (larg + 8, 34), (0, 0, 0, 0))
    cd = ImageDraw.Draw(camada)
    cd.polygon([(4, 6), (larg, 2), (larg + 4, 28), (0, 32)], fill=(242, 193, 78, 150))
    return camada.rotate(ang, expand=True), (cx, cy)


def polaroid(angulo):
    """Polaroid com a peça 4:5 da demo, girada pelo ângulo dado."""
    camada = Image.new("RGBA", (300, 400), (0, 0, 0, 0))
    d = ImageDraw.Draw(camada)
    d.rectangle([10, 10, 290, 390], fill=(255, 253, 246, 255))
    d.rectangle([28, 28, 272, 333], fill=PALETA[0] + (255,))
    d.ellipse([205, 38, 265, 98], fill=PALETA[2] + (255,))
    d.ellipse([180, 30, 222, 72], fill=PALETA[3] + (255,))
    d.rectangle([46, 128, 106, 134], fill=PALETA[2] + (255,))
    linhas = ["Sua marca", "merece ser", "reconhecida", "de longe"]
    for i, linha in enumerate(linhas):
        d.text((46, 148 + i * 40), linha, font=fonte(29, True), fill=(255, 255, 255, 255))
    d.text((46, 308), "Ateliê Aurora", font=fonte(15), fill=(255, 255, 255, 255))
    d.text((150, 352), "peça 4:5 · 1080×1350", font=fonte(15), fill=(74, 56, 38, 255),
           anchor="ma")
    return camada.rotate(angulo, expand=True, resample=Image.BICUBIC)


def cena(quadro=0, total=12):
    img = Image.new("RGB", (W, H), (201, 168, 118))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(0, H, 26):  # pauta do papel kraft
        d.line([(0, y), (W, y)], fill=(90, 64, 40, 26), width=2)
    # Recorte rasgado do título.
    d.polygon([(28, 26), (300, 18), (560, 24), (792, 18), (788, 108), (520, 116),
               (240, 110), (30, 114)], fill=(255, 253, 246, 255))
    d.text((48, 34), "ARA 816 · Social Criativo", font=fonte(31, True), fill=(23, 63, 53))
    d.text((48, 76), "conteúdo visual para redes com identidade própria",
           font=fonte(16), fill=(107, 81, 54))
    # Paleta colada como amostras.
    for i, cor in enumerate(PALETA):
        x = 586 + i * 40
        d.rectangle([x, 38, x + 32, 66], fill=cor, outline=(255, 253, 246), width=2)
    d.text((586, 72), "#173F35 … #2A9D8F", font=fonte(12), fill=(90, 70, 50))
    # Polaroid balançando (animação do GIF).
    ang = -2.4 + 2.4 * math.sin(2 * math.pi * quadro / total)
    pol = polaroid(ang)
    pol = pol.resize((232, int(pol.height * 232 / pol.width)), Image.BICUBIC)
    img.paste(pol, (52, 130), pol)
    # Fita sobre a polaroid.
    camada, _ = fita(d, 0, 0)
    img.paste(camada, (112, 124), camada)
    d = ImageDraw.Draw(img, "RGBA")
    # Recorte de dados reais da demo.
    d.polygon([(372, 140), (792, 132), (788, 318), (376, 326)], fill=(244, 233, 216, 255))
    d.text((396, 152), "texto da peça", font=fonte(14, True), fill=(107, 81, 54))
    d.text((396, 176), "“Sua marca merece ser", font=fonte(20, True), fill=(58, 44, 28))
    d.text((396, 202), "reconhecida de longe”", font=fonte(20, True), fill=(58, 44, 28))
    for i, (fmt, dim) in enumerate([("1:1", "1080×1080"), ("4:5", "1080×1350"),
                                    ("9:16", "1080×1920")]):
        x = 396 + i * 128
        sel = fmt == "4:5"
        d.rectangle([x, 244, x + 112, 292], fill=(253, 238, 231) if sel else (255, 253, 246),
                    outline=(231, 111, 81) if sel else (176, 141, 95), width=3 if sel else 2)
        d.text((x + 56, 252), fmt, font=fonte(19, True), fill=(23, 63, 53), anchor="ma")
        d.text((x + 56, 274), dim, font=fonte(12), fill=(107, 81, 54), anchor="ma")
    # Selo de contraste que "carimba" no meio da animação.
    if quadro >= total // 3:
        d.rectangle([396, 300, 770, 330], outline=(23, 63, 53), width=2)
        d.text((583, 306), "fonte 148px · 4 linhas · contraste 11,67:1 (AAA)",
               font=fonte(13, True), fill=(23, 63, 53), anchor="ma")
    # Post-its da semana.
    for i, (dia, hora, fmt) in enumerate(SEMANA):
        x = 372 + i * 60
        y = 344 + (4 if i % 2 else 0)
        d.rectangle([x, y, x + 54, y + 84], fill=POSTITS[i])
        d.rectangle([x + 12, y - 7, x + 42, y + 5], fill=(255, 255, 255, 130))
        d.text((x + 27, y + 12), dia, font=fonte(15, True), fill=(58, 44, 28), anchor="ma")
        d.text((x + 27, y + 36), hora, font=fonte(12), fill=(58, 44, 28), anchor="ma")
        d.text((x + 27, y + 54), fmt, font=fonte(12, True), fill=(23, 63, 53), anchor="ma")
    d.text((372, 438), "mesa de colagem local · 127.0.0.1:8160 · nada sai da máquina",
           font=fonte(14), fill=(70, 52, 32))
    return img


def main():
    assets = os.path.join(RAIZ, "assets")
    os.makedirs(assets, exist_ok=True)
    cena(quadro=6).save(os.path.join(assets, "print.png"))
    quadros = [cena(q) for q in range(12)]
    quadros[0].save(os.path.join(assets, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets/print.png e assets/demo.gif gerados (820x460, 12 quadros)")


if __name__ == "__main__":
    main()
