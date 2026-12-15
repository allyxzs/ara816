// demo.go — demonstração determinística e offline do ARA 816.
package main

import (
	"fmt"
	"strings"
)

// PerfilDemo é a identidade fictícia usada na demo, no gráfico e nos testes.
var PerfilDemo = Perfil{
	Nome:    "Ateliê Aurora",
	Paleta:  []string{"#173F35", "#F4E9D8", "#E76F51", "#F2C14E", "#2A9D8F"},
	Fonte:   "Georgia, 'Times New Roman', serif",
	Pilares: []string{"Bastidores", "Dicas práticas", "Depoimentos", "Ofertas"},
}

const textoDemo = "Sua marca merece ser reconhecida de longe"
const sementeDemo = 816

// RodarDemo monta o relatório fixo da demo (valores conferidos no README).
func RodarDemo() string {
	var b strings.Builder
	b.WriteString("ARA 816 — Social Criativo · demo determinística (offline)\n")
	fmt.Fprintf(&b, "perfil: %s · paleta %s · fonte %s\n",
		PerfilDemo.Nome, strings.Join(PerfilDemo.Paleta, " "), PerfilDemo.Fonte)
	fmt.Fprintf(&b, "pilares: %s\n\n", strings.Join(PerfilDemo.Pilares, " · "))

	fmt.Fprintf(&b, "arte de exemplo: %q\n", textoDemo)
	for _, f := range Formatos {
		arte, _ := GerarArte(PerfilDemo, textoDemo, f.Nome)
		fmt.Fprintf(&b, "  %s %dx%d (%s): fonte %dpx, %d linhas, texto %s sobre %s, contraste %.2f:1 (%s)\n",
			f.Nome, f.Largura, f.Altura, f.Uso, arte.Ajuste.Tamanho, len(arte.Ajuste.Linhas),
			arte.CorTexto, arte.CorFundo, arte.Contraste, arte.Nivel)
	}

	b.WriteString("\ncalendário editorial da semana (semente 816):\n")
	for _, d := range CalendarioSemanal(PerfilDemo.Pilares, sementeDemo) {
		fmt.Fprintf(&b, "  %-8s %s  %-16s formato %-4s tema %s\n", d.Dia, d.Horario, d.Pilar, d.Formato, d.Tema)
	}

	leg, _ := GerarLegenda("dicas", sementeDemo)
	fmt.Fprintf(&b, "\nlegenda do tema %q (semente 816):\n  %s\n  %s\n",
		leg.Tema, leg.Texto, strings.Join(leg.Hashtags, " "))
	b.WriteString("\nNada saiu desta máquina: artes, calendário e legendas são gerados localmente.\n")
	return b.String()
}
