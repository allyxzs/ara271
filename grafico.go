package main

import (
	"fmt"
	"strings"
)

// Gráfico SVG determinístico: pulso por dimensão, gradiente colorido no preto.
func graficoSVG(r Relatorio) string {
	cores := []string{"#f43f5e", "#f59e0b", "#84cc16", "#06b6d4", "#8b5cf6", "#ec4899"}
	altura := 120 + 44*len(r.Dimensoes)
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"880\" height=\"%d\" viewBox=\"0 0 %d %d\">\n",
		altura, 880, altura)
	fmt.Fprintf(&b, "<rect width=\"880\" height=\"%d\" fill=\"#050505\"/>\n", altura)
	b.WriteString("<defs><linearGradient id=\"g\" x1=\"0\" y1=\"0\" x2=\"1\" y2=\"0\">" +
		"<stop offset=\"0\" stop-color=\"#f43f5e\"/><stop offset=\".25\" stop-color=\"#f59e0b\"/>" +
		"<stop offset=\".5\" stop-color=\"#84cc16\"/><stop offset=\".75\" stop-color=\"#06b6d4\"/>" +
		"<stop offset=\"1\" stop-color=\"#8b5cf6\"/></linearGradient></defs>\n")
	b.WriteString("<text x=\"36\" y=\"48\" font-family=\"sans-serif\" font-size=\"26\" font-weight=\"bold\" fill=\"#fafafa\">Pulso de pertencimento por dimensão</text>\n")
	fmt.Fprintf(&b, "<text x=\"36\" y=\"76\" font-family=\"sans-serif\" font-size=\"14\" fill=\"#a3a3a3\">%s · índice %.1f/100 (demo offline)</text>\n",
		escaparXML(r.Comunidade), r.IndicePulso)
	for i, d := range r.Dimensoes {
		y := 108 + 44*i
		w := int(430 * d.PulsoPct / 100)
		fmt.Fprintf(&b, "<text x=\"36\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#e5e5e5\">%s</text>\n",
			y+16, escaparXML(d.Nome))
		fmt.Fprintf(&b, "<rect x=\"300\" y=\"%d\" width=\"430\" height=\"20\" rx=\"10\" fill=\"#262626\"/>\n", y)
		fmt.Fprintf(&b, "<rect x=\"300\" y=\"%d\" width=\"%d\" height=\"20\" rx=\"10\" fill=\"%s\"/>\n",
			y, w, cores[i%len(cores)])
		fmt.Fprintf(&b, "<text x=\"744\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" font-weight=\"bold\" fill=\"#fafafa\">%.1f/5</text>\n",
			y+16, d.Nota)
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;")
	return r.Replace(s)
}
