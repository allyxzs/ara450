#!/usr/bin/env python3
"""Gera assets/demo.gif e assets/print.png (820x460) do ARA 450 Cúpula.

Cena desenhada com PIL: cúpula de cobre aberta, telescópio de latão
girando (slew) até a constelação dos seis sinais, estrelas acendendo
uma a uma e o caderno de observação recebendo a nota 89,5.
Determinístico: mesmas entradas, mesmos quadros.
"""
import math
import os
import random

from PIL import Image, ImageDraw, ImageFont

W, H = 820, 460
RAIZ = os.path.join(os.path.dirname(__file__), "..")
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
SERIF_B = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"
MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"

# (estrela, sinal, nota, x, y) — valores-âncora da demo
SINAIS = [
    ("Vega", "README", 100, 300, 118),
    ("Altair", "Testes", 75, 392, 78),
    ("Deneb", "CI", 100, 484, 112),
    ("Polaris", "Licença", 100, 568, 70),
    ("Antares", "Changelog", 85, 644, 118),
    ("Sirius", "Git local", 80, 700, 188),
]


def fonte(caminho, tamanho):
    return ImageFont.truetype(caminho, tamanho)


def cor_estrela(nota):
    if nota >= 90:
        return (255, 233, 168)
    if nota >= 75:
        return (245, 201, 123)
    return (224, 138, 122)


def ceu(d):
    for y in range(H):
        t = y / H
        d.line([(0, y), (W, y)], fill=(int(10 + 6 * t), int(15 + 5 * t), int(40 - 12 * t)))
    rng = random.Random(450)  # estrelas de fundo, semente fixa
    for i in range(150):
        x = rng.randrange(4, W - 4)
        y = rng.randrange(4, 330)
        r = 1 + (rng.random() < 0.18)
        brilho = rng.randrange(90, 235)
        d.ellipse([x - r, y - r, x + r, y + r], fill=(brilho, min(255, brilho + 14), 255))
    # lua crescente
    d.ellipse([736, 24, 778, 66], fill=(242, 231, 201))
    d.ellipse([724, 18, 764, 60], fill=(13, 19, 52))


def cupula_e_telescopio(d, abertura, giro):
    """abertura 0..1 (fenda da cúpula), giro em graus do tubo."""
    # morro e pinheiros
    d.polygon([(0, 430), (200, 408), (460, 428), (820, 416), (820, 460), (0, 460)], fill=(7, 11, 28))
    for x, alt in [(500, 34), (560, 26), (640, 38), (716, 28)]:
        d.polygon([(x, 434), (x + 13, 434 - alt), (x + 26, 434)], fill=(16, 32, 40))
    # cúpula de cobre (metade esquerda fixa + metade que desliza)
    deslize = int(58 * abertura)
    d.pieslice([18, 252, 282, 516], 180, 270, fill=(44, 79, 69), outline=(201, 164, 92), width=2)
    d.rectangle([18, 384, 150, 430], fill=(44, 79, 69), outline=(201, 164, 92), width=2)
    d.pieslice([18 + deslize, 252, 282 + deslize, 516], 270, 360, fill=(36, 66, 58), outline=(201, 164, 92), width=2)
    d.rectangle([150 + deslize, 384, 282 + deslize, 430], fill=(36, 66, 58), outline=(201, 164, 92), width=2)
    if abertura > 0.05:  # fenda escura entre as metades
        d.polygon([(146, 262), (150 + deslize, 262), (150 + deslize, 430), (146, 430)], fill=(5, 8, 20))
    for x in range(38, 270, 34):  # rebites de latão
        d.ellipse([x, 412, x + 6, 418], fill=(201, 164, 92))
    d.rectangle([10, 428, 300, 442], fill=(28, 21, 11), outline=(201, 164, 92), width=2)
    d.rectangle([66, 392, 98, 428], fill=(18, 13, 6), outline=(201, 164, 92), width=2)
    d.ellipse([88, 408, 94, 414], fill=(232, 200, 126))
    # telescópio: tubo de latão girando em torno da montagem
    cx, cy = 168, 366
    ang = math.radians(giro)
    comp, larg = 178, 17
    dx, dy = math.cos(ang), -math.sin(ang)
    px, py = -dy, dx
    ponta = (cx + dx * comp, cy + dy * comp)
    tubo = [
        (cx + px * larg, cy + py * larg), (ponta[0] + px * larg, ponta[1] + py * larg),
        (ponta[0] - px * larg, ponta[1] - py * larg), (cx - px * larg, cy - py * larg),
    ]
    d.polygon(tubo, fill=(185, 143, 69), outline=(110, 83, 32))
    meio = (cx + dx * comp * 0.62, cy + dy * comp * 0.62)
    d.line([(meio[0] + px * larg, meio[1] + py * larg), (meio[0] - px * larg, meio[1] - py * larg)],
           fill=(110, 83, 32), width=5)
    r = 21  # lente
    d.ellipse([ponta[0] - r, ponta[1] - r, ponta[0] + r, ponta[1] + r],
              fill=(188, 210, 255), outline=(232, 200, 126), width=4)
    d.ellipse([ponta[0] - 8, ponta[1] - 8, ponta[0] + 8, ponta[1] + 8], fill=(234, 241, 255))
    ocular = (cx - dx * 34, cy - dy * 34)
    d.line([(cx, cy), ocular], fill=(110, 83, 32), width=11)
    for pe in [(cx - 44, 438), (cx + 4, 438), (cx + 48, 438)]:  # tripé
        d.line([(cx, cy), pe], fill=(138, 106, 47), width=7)
    d.ellipse([cx - 14, cy - 14, cx + 14, cy + 14], fill=(42, 33, 19), outline=(201, 164, 92), width=3)


def constelacao(d, acesas, pulso=0):
    for i in range(min(acesas, len(SINAIS) - 1)):
        a, b = SINAIS[i], SINAIS[i + 1]
        for t in range(0, 20, 2):  # linha tracejada da carta
            x1 = a[3] + (b[3] - a[3]) * t / 20
            y1 = a[4] + (b[4] - a[4]) * t / 20
            x2 = a[3] + (b[3] - a[3]) * (t + 1) / 20
            y2 = a[3 + 1] + (b[4] - a[4]) * (t + 1) / 20
            d.line([(x1, y1), (x2, y2)], fill=(125, 143, 201), width=1)
    for i, (estrela, sinal, nota, x, y) in enumerate(SINAIS):
        if i >= acesas:
            d.ellipse([x - 2, y - 2, x + 2, y + 2], fill=(90, 104, 160))
            continue
        cor = cor_estrela(nota)
        r = 4 + nota / 100 * 9 + (2 if pulso and i == acesas - 1 else 0)
        d.ellipse([x - r * 1.9, y - r * 1.9, x + r * 1.9, y + r * 1.9], fill=(38, 40, 58))
        alcance = r * 2.4
        d.line([(x - alcance, y), (x + alcance, y)], fill=cor, width=2)
        d.line([(x, y - alcance), (x, y + alcance)], fill=cor, width=2)
        d.ellipse([x - r, y - r, x + r, y + r], fill=cor)
        d.text((x, y + r + 8), estrela, font=fonte(SERIF, 15), fill=(242, 231, 201), anchor="ma")
        d.text((x, y + r + 26), f"{sinal} {nota}", font=fonte(MONO, 11.5), fill=(174, 186, 221), anchor="ma")


def caderno(d, nota_texto, linhas_visiveis):
    x0, y0, x1, y1 = 468, 252, 796, 442
    d.rectangle([x0 + 6, y0 + 8, x1 + 6, y1 + 8], fill=(0, 0, 0))
    d.rectangle([x0, y0, x1, y1], fill=(244, 236, 212), outline=(183, 166, 120), width=2)
    d.rectangle([x0, y0, x0 + 12, y1], fill=(93, 70, 50))
    for y in range(y0 + 30, y1 - 8, 24):
        d.line([(x0 + 14, y), (x1 - 10, y)], fill=(221, 208, 171), width=1)
    d.line([(x0 + 44, y0 + 6), (x0 + 44, y1 - 6)], fill=(196, 120, 110), width=2)
    d.text((x0 + 56, y0 + 10), "caderno de observação", font=fonte(MONO, 12), fill=(107, 90, 51))
    d.text((x0 + 56, y0 + 30), nota_texto, font=fonte(SERIF_B, 40), fill=(36, 49, 94))
    d.text((x0 + 196, y0 + 48), "SAUDÁVEL", font=fonte(MONO, 15), fill=(60, 90, 60))
    d.rectangle([x0 + 190, y0 + 44, x0 + 292, y0 + 70], outline=(60, 90, 60), width=2)
    entradas = [
        ("README", "+20 de 20"), ("Testes", "+15 de 20"), ("CI", "+15 de 15"),
        ("Licença", "+15 de 15"), ("Changelog", "+8,5 de 10"), ("Git local", "+16 de 20"),
    ]
    for i, (nome, valor) in enumerate(entradas[:linhas_visiveis]):
        y = y0 + 84 + i * 17
        d.text((x0 + 56, y), f"* {nome}", font=fonte(SERIF, 14.5), fill=(51, 48, 42))
        d.text((x1 - 18, y + 1), valor, font=fonte(MONO, 12.5), fill=(110, 103, 90), anchor="ra")


def quadro(abertura, giro, acesas, nota_texto, linhas, pulso=0):
    img = Image.new("RGB", (W, H))
    d = ImageDraw.Draw(img)
    ceu(d)
    d.text((28, 22), "ARA 450 · Cúpula", font=fonte(SERIF_B, 27), fill=(242, 231, 201))
    d.text((28, 56), "cada sinal, uma estrela", font=fonte(SERIF, 16), fill=(174, 186, 221))
    constelacao(d, acesas, pulso)
    cupula_e_telescopio(d, abertura, giro)
    if linhas > 0 or nota_texto:
        caderno(d, nota_texto, linhas)
    d.text((28, 442), "sinais locais · sem rede", font=fonte(MONO, 11.5), fill=(125, 143, 201))
    return img


def main():
    quadros = []
    # 1) cúpula fechada, céu apagado
    for i in range(4):
        quadros.append(quadro(0, 18, 0, "", 0))
    # 2) a fenda abre e o telescópio gira (slew)
    for i in range(1, 9):
        t = i / 8
        quadros.append(quadro(t, 18 + 30 * t, 0, "", 0))
    # 3) as estrelas acendem uma a uma; o caderno anota
    notas = ["20,0", "35,0", "50,0", "65,0", "73,5", "89,5"]
    for i in range(6):
        quadros.append(quadro(1, 48, i + 1, notas[i], i + 1, pulso=1))
        quadros.append(quadro(1, 48, i + 1, notas[i], i + 1))
    # 4) repouso na observação completa
    for _ in range(8):
        quadros.append(quadro(1, 48, 6, "89,5", 6))
    destino_gif = os.path.join(RAIZ, "assets", "demo.gif")
    quadros[0].save(destino_gif, save_all=True, append_images=quadros[1:],
                    duration=240, loop=0, optimize=True)
    print("demo.gif:", len(quadros), "quadros", quadros[0].size)
    # print: observação completa, com leve variação de enquadramento
    img = quadro(1, 48, 6, "89,5", 6)
    destino_png = os.path.join(RAIZ, "assets", "print.png")
    img.save(destino_png)
    print("print.png:", img.size)


if __name__ == "__main__":
    main()
