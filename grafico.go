// Gráfico SVG determinístico gerado a partir do relatório da demo:
// carta celeste com as seis estrelas (brilho = nota do sinal)
// ligadas como constelação, e barras da contribuição ponderada.
package main

import (
	"fmt"
	"math"
	"strings"
)

// posições fixas das estrelas na carta (x, y) dentro de 820×460
var posicoesEstrelas = [][2]float64{
	{150, 120}, {285, 82}, {420, 128}, {545, 76}, {655, 132}, {725, 210},
}

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

// GraficoSVG devolve o SVG completo; mesma entrada, mesmos bytes.
func GraficoSVG(rel Relatorio) string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460" role="img" aria-label="Carta celeste do ARA 450 Cúpula">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#0b1026"/>` + "\n")
	// estrelas de fundo determinísticas (grade pseudoaleatória fixa)
	for i := 0; i < 90; i++ {
		x := float64((i*137 + 41) % 820)
		y := float64((i*89 + 23) % 300)
		r := 0.7 + float64(i%3)*0.45
		op := 0.25 + float64(i%5)*0.13
		fmt.Fprintf(&b, `<circle cx="%.0f" cy="%.0f" r="%.2f" fill="#dfe6ff" opacity="%.2f"/>`+"\n", x, y, r, op)
	}
	// cúpula aberta + telescópio (silhueta no horizonte)
	b.WriteString(`<path d="M40 400 A120 120 0 0 1 200 292 L236 400 Z" fill="#16204a" stroke="#c9a45c" stroke-width="2"/>` + "\n")
	b.WriteString(`<path d="M196 300 L300 196 L322 218 L226 322 Z" fill="#1d2a5e" stroke="#c9a45c" stroke-width="2"/>` + "\n")
	b.WriteString(`<circle cx="312" cy="207" r="17" fill="none" stroke="#e8c87e" stroke-width="4"/>` + "\n")
	b.WriteString(`<rect x="0" y="400" width="820" height="60" fill="#070b1c"/>` + "\n")
	b.WriteString(`<text x="40" y="48" font-family="Georgia, serif" font-size="27" fill="#f2e7c9">ARA 450 · Cúpula</text>` + "\n")
	fmt.Fprintf(&b, `<text x="40" y="74" font-family="Georgia, serif" font-style="italic" font-size="15" fill="#aebadd">cada sinal, uma estrela — nota %s/100 (%s) · %s</text>`+"\n",
		fmtNota(rel.Nota), escaparXML(rel.Conceito), escaparXML(rel.Projeto))
	// linhas da constelação
	for i := 0; i+1 < len(rel.Sinais) && i+1 < len(posicoesEstrelas); i++ {
		p, q := posicoesEstrelas[i], posicoesEstrelas[i+1]
		fmt.Fprintf(&b, `<line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#7d8fc9" stroke-width="1.2" stroke-dasharray="4 4" opacity="0.75"/>`+"\n", p[0], p[1], q[0], q[1])
	}
	// estrelas dos sinais: raio e brilho proporcionais à nota
	for i, s := range rel.Sinais {
		if i >= len(posicoesEstrelas) {
			break
		}
		p := posicoesEstrelas[i]
		raio := 4 + s.Nota/100*10
		brilho := 0.35 + s.Nota/100*0.65
		cor := "#ffe9a8"
		if s.Nota < 50 {
			cor = "#e08a7a"
		} else if s.Nota < 75 {
			cor = "#f5c97b"
		}
		fmt.Fprintf(&b, `<circle cx="%.0f" cy="%.0f" r="%.1f" fill="%s" opacity="%.2f"/>`+"\n", p[0], p[1], raio*2.1, cor, brilho*0.22)
		fmt.Fprintf(&b, `<circle cx="%.0f" cy="%.0f" r="%.1f" fill="%s" opacity="%.2f"/>`+"\n", p[0], p[1], raio, cor, brilho)
		// cruz de difração
		alcance := raio * (1.6 + s.Nota/100)
		fmt.Fprintf(&b, `<path d="M%.0f %.0f H%.0f M%.0f %.0f V%.0f" stroke="%s" stroke-width="1.4" opacity="%.2f"/>`+"\n",
			p[0]-alcance, p[1], p[0]+alcance, p[0], p[1]-alcance, p[1]+alcance, cor, brilho*0.8)
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" text-anchor="middle" font-family="Georgia, serif" font-size="14" fill="#f2e7c9">%s</text>`+"\n",
			p[0], p[1]+raio+20, escaparXML(s.Estrela))
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" text-anchor="middle" font-family="'Courier New', monospace" font-size="12" fill="#aebadd">%s %s</text>`+"\n",
			p[0], p[1]+raio+37, escaparXML(s.Nome), fmtNota(s.Nota))
	}
	// barras de contribuição ponderada (caderno, parte inferior)
	x0, y0, larguraMax := 330.0, 292.0, 300.0
	b.WriteString(`<text x="330" y="282" font-family="'Courier New', monospace" font-size="12" fill="#aebadd">contribuição ponderada (peso → pontos na nota)</text>` + "\n")
	for i, s := range rel.Sinais {
		y := y0 + float64(i)*19
		largura := math.Max(2, s.Contribuicao/20*larguraMax)
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" text-anchor="end" font-family="Georgia, serif" font-size="12.5" fill="#e6ddc4">%s</text>`+"\n", x0-8, y+4, escaparXML(s.Nome))
		fmt.Fprintf(&b, `<rect x="%.0f" y="%.0f" width="%.1f" height="11" fill="#c9a45c" opacity="0.9"/>`+"\n", x0, y-8, largura)
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-family="'Courier New', monospace" font-size="12" fill="#f2e7c9">+%s de %s</text>`+"\n",
			x0+largura+8, y+4, fmtNota(s.Contribuicao), fmtNota(s.Peso))
	}
	b.WriteString(`<text x="40" y="442" font-family="'Courier New', monospace" font-size="11.5" fill="#7d8fc9">sinais locais apenas · sem rede · github nunca consultado</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
