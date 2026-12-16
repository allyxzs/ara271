"""Gera print.png, demo.gif e logo.svg do ARA 271 (PIL, offline).

O print reflete a UI real: preto, gradiente colorido, linha de pulso.
"""
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ASSETS = os.path.join(RAIZ, "assets")
CORES = ["#f43f5e", "#f59e0b", "#84cc16", "#06b6d4", "#8b5cf6", "#ec4899"]
TEXTO, SUAVE = "#fafafa", "#a3a3a3"


def fonte(tamanho, negrito=False):
    nome = ("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
            else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf")
    return ImageFont.truetype(nome, tamanho) if os.path.exists(nome) \
        else ImageFont.load_default()


def cena(largura, altura, progresso=1.0):
    img = Image.new("RGB", (largura, altura), "#050505")
    d = ImageDraw.Draw(img, "RGBA")
    faixa = largura / len(CORES)
    for i, cor in enumerate(CORES):
        d.rectangle([i * faixa, 0, (i + 1) * faixa, 8], fill=cor)
    m = int(largura * .045)
    d.rounded_rectangle([m, m, m + 64, m + 64], 16, fill="#f59e0b")
    d.text((m + 10, m + 18), "271", font=fonte(24, True), fill="#050505")
    d.text((m + 84, m + 2), "Diversidade & Pertencimento",
           font=fonte(32, True), fill=TEXTO)
    d.text((m + 84, m + 44), "comunidades inclusivas e acolhedoras",
           font=fonte(17), fill=SUAVE)
    y = m + 100
    d.rounded_rectangle([m, y, largura * .38, y + 190], 26,
                        fill=(255, 255, 255, 12), outline=(255, 255, 255, 34))
    d.text((m + 26, y + 20), "PULSO DE PERTENCIMENTO", font=fonte(13, True), fill=SUAVE)
    d.text((m + 26, y + 44), f"{74.5 * progresso:.1f}", font=fonte(80, True), fill=TEXTO)
    d.text((m + 26, y + 142), "272 respostas · práticas 62,5%",
           font=fonte(14), fill=SUAVE)
    x0 = largura * .42
    d.rounded_rectangle([x0, y, largura - m, y + 190], 26,
                        fill=(255, 255, 255, 12), outline=(255, 255, 255, 34))
    d.text((x0 + 26, y + 20), "O BATIMENTO DA COMUNIDADE",
           font=fonte(13, True), fill=SUAVE)
    notas = [84, 62, 52, 76, 80, 88]
    base = y + 140
    pontos = [(x0 + 26, base - 30)]
    for i, nota in enumerate(notas):
        x = x0 + 70 + i * (largura - m - x0 - 120) / 5
        pontos += [(x - 26, base - 30),
                   (x, base - 30 - (nota - 40) * 1.5 * progresso),
                   (x + 26, base - 30)]
    pontos.append((largura - m - 26, base - 30))
    for i in range(len(pontos) - 1):
        d.line([pontos[i], pontos[i + 1]], fill=CORES[i % len(CORES)], width=5)
    dimensoes = [("Acolhimento", 4.2), ("Voz e participação", 3.1),
                 ("Acessibilidade", 2.6), ("Representatividade", 3.8),
                 ("Segurança psicológica", 4.0), ("Pertencimento", 4.4)]
    y += 230
    d.rounded_rectangle([m, y, largura - m, y + 300], 26,
                        fill=(255, 255, 255, 10), outline=(255, 255, 255, 30))
    for i, (nome, nota) in enumerate(dimensoes):
        yy = y + 24 + i * 46
        d.text((m + 26, yy), nome, font=fonte(16), fill=TEXTO)
        bx = m + 330
        d.rounded_rectangle([bx, yy + 2, largura - m - 120, yy + 18], 8, fill="#262626")
        d.rounded_rectangle([bx, yy + 2,
                             bx + (largura - m - 120 - bx) * nota / 5 * progresso,
                             yy + 18], 8, fill=CORES[i])
        d.text((largura - m - 96, yy), f"{nota:.1f}/5".replace(".", ","),
               font=fonte(16, True), fill=TEXTO)
    return img


def main():
    os.makedirs(ASSETS, exist_ok=True)
    cena(1280, 800).save(os.path.join(ASSETS, "print.png"))
    quadros = [cena(800, 500, p / 11) for p in range(12)]
    quadros[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    paradas = "".join(
        f'<stop offset="{i / (len(CORES) - 1):.2f}" stop-color="{c}"/>'
        for i, c in enumerate(CORES))
    logo = ('<svg xmlns="http://www.w3.org/2000/svg" width="160" height="160" '
            'viewBox="0 0 160 160"><defs><linearGradient id="g" x1="0" y1="0" '
            f'x2="1" y2="0">{paradas}</linearGradient></defs>'
            '<rect width="160" height="160" rx="38" fill="#050505"/>'
            '<polyline points="14,86 44,86 60,44 82,116 98,66 112,86 146,86" '
            'fill="none" stroke="url(#g)" stroke-width="11" '
            'stroke-linejoin="round" stroke-linecap="round"/></svg>\n')
    with open(os.path.join(ASSETS, "logo.svg"), "w", encoding="utf-8") as f:
        f.write(logo)
    print("assets gerados: print.png, demo.gif, logo.svg")


if __name__ == "__main__":
    main()
