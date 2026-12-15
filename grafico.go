// grafico.go — assets/grafico.svg gerado pelo próprio código:
// a grade da semana, uma coluna por dia, com a peça no seu formato real.
package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha a grade de formatos/peças da semana da demo.
// Determinístico byte a byte.
func GraficoSVG() string {
	semana := CalendarioSemanal(PerfilDemo.Pilares, sementeDemo)
	const W, H = 980, 560
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", W, H, W, H)
	b.WriteString(`<rect width="980" height="560" fill="#F4E9D8"/>` + "\n")
	b.WriteString(`<text x="40" y="52" font-family="Georgia, serif" font-size="30" font-weight="bold" fill="#173F35">Semana do Ateliê Aurora — grade de peças</text>` + "\n")
	b.WriteString(`<text x="40" y="82" font-family="Georgia, serif" font-size="17" fill="#5A4632">cada coluna é um dia; a peça aparece na proporção do formato (1:1, 4:5, 9:16)</text>` + "\n")
	colW := 124
	for i, d := range semana {
		f, _ := BuscarFormato(d.Formato)
		x := 40 + i*(colW+8)
		cor := PerfilDemo.Paleta[i%len(PerfilDemo.Paleta)]
		// Peça com largura fixa de 104 e altura proporcional ao formato,
		// limitada para caber na grade.
		ph := 104 * f.Altura / f.Largura
		if ph > 300 {
			ph = 300
		}
		pw := ph * f.Largura / f.Altura
		px := x + (colW-pw)/2
		py := 120 + (300-ph)/2
		fmt.Fprintf(&b, `<rect x="%d" y="110" width="%d" height="330" rx="6" fill="#FFFDF6" stroke="#D8C7A8"/>`+"\n", x, colW)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`+"\n", px, py, pw, ph, cor)
		fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="16" fill="%s" opacity="0.9"/>`+"\n",
			px+pw-18, py+20, PerfilDemo.Paleta[(i+2)%len(PerfilDemo.Paleta)])
		fmt.Fprintf(&b, `<text x="%d" y="468" text-anchor="middle" font-family="Georgia, serif" font-size="16" font-weight="bold" fill="#173F35">%s</text>`+"\n",
			x+colW/2, escaparXML(d.Dia))
		fmt.Fprintf(&b, `<text x="%d" y="490" text-anchor="middle" font-family="Georgia, serif" font-size="13" fill="#5A4632">%s · %s</text>`+"\n",
			x+colW/2, d.Horario, d.Formato)
		fmt.Fprintf(&b, `<text x="%d" y="510" text-anchor="middle" font-family="Georgia, serif" font-size="13" fill="#5A4632">%s</text>`+"\n",
			x+colW/2, escaparXML(d.Pilar))
	}
	b.WriteString(`<text x="40" y="542" font-family="Georgia, serif" font-size="14" fill="#5A4632">ARA 816 Social Criativo — gerado localmente, sem nuvem</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
