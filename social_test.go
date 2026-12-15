package main

import (
	"math"
	"strings"
	"testing"
)

func TestFormatos(t *testing.T) {
	esperados := map[string][2]int{"1:1": {1080, 1080}, "4:5": {1080, 1350}, "9:16": {1080, 1920}}
	for nome, dim := range esperados {
		f, err := BuscarFormato(nome)
		if err != nil || f.Largura != dim[0] || f.Altura != dim[1] {
			t.Fatalf("formato %s: %+v err=%v", nome, f, err)
		}
	}
	if _, err := BuscarFormato("16:9"); err == nil {
		t.Fatal("formato inválido deveria falhar")
	}
}

func TestContrasteWCAG(t *testing.T) {
	// Preto sobre branco é o máximo teórico: 21:1.
	r, err := Contraste("#000000", "#FFFFFF")
	if err != nil || math.Abs(r-21) > 0.01 {
		t.Fatalf("preto/branco = %.4f err=%v", r, err)
	}
	// Mesma cor: 1:1.
	if r, _ := Contraste("#173F35", "#173F35"); math.Abs(r-1) > 0.001 {
		t.Fatalf("mesma cor = %.4f", r)
	}
	if NivelWCAG(21) != "AAA" || NivelWCAG(4.6) != "AA" || NivelWCAG(3.2) != "AA para texto grande" || NivelWCAG(2) != "reprovado" {
		t.Fatal("níveis WCAG errados")
	}
	if _, err := Contraste("verde", "#FFFFFF"); err == nil {
		t.Fatal("cor inválida deveria falhar")
	}
}

func TestQuebrarTexto(t *testing.T) {
	linhas := QuebrarTexto("Sua marca merece ser reconhecida de longe", 12)
	for _, l := range linhas {
		if len([]rune(l)) > 12 {
			t.Fatalf("linha longa demais: %q", l)
		}
	}
	if strings.Join(linhas, " ") != "Sua marca merece ser reconhecida de longe" {
		t.Fatalf("quebra perdeu palavras: %v", linhas)
	}
	// Palavra maior que o limite é cortada sem travar.
	if got := QuebrarTexto("supercalifragilistico", 5); len(got) != 5 {
		t.Fatalf("corte de palavra longa: %v", got)
	}
}

func TestAjustarFonteEncolheComTextoLongo(t *testing.T) {
	curto := AjustarFonte("Oi!", 864, 594)
	longo := AjustarFonte(strings.Repeat("palavra ", 40), 864, 594)
	if curto.Tamanho <= longo.Tamanho {
		t.Fatalf("texto longo deveria usar fonte menor: curto=%d longo=%d", curto.Tamanho, longo.Tamanho)
	}
}

func TestGerarArte(t *testing.T) {
	for _, f := range Formatos {
		a, err := GerarArte(PerfilDemo, textoDemo, f.Nome)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(a.SVG, `viewBox="0 0 `) || !strings.Contains(a.SVG, "Ateliê Aurora") {
			t.Fatalf("SVG %s incompleto", f.Nome)
		}
		if a.Contraste < 4.5 {
			t.Fatalf("contraste da demo %s abaixo de AA: %.2f", f.Nome, a.Contraste)
		}
		// Determinística byte a byte.
		b, _ := GerarArte(PerfilDemo, textoDemo, f.Nome)
		if a.SVG != b.SVG {
			t.Fatalf("arte %s não determinística", f.Nome)
		}
	}
	if _, err := GerarArte(PerfilDemo, "x", "3:2"); err == nil {
		t.Fatal("formato inválido deveria falhar")
	}
}

func TestCalendarioSemanal(t *testing.T) {
	semana := CalendarioSemanal(PerfilDemo.Pilares, sementeDemo)
	if len(semana) != 7 || semana[0].Dia != "segunda" || semana[6].Dia != "domingo" {
		t.Fatalf("semana errada: %+v", semana)
	}
	// Rodízio de pilares e formatos.
	if semana[0].Pilar != "Bastidores" || semana[4].Pilar != "Bastidores" {
		t.Fatalf("rodízio de pilares: %+v", semana)
	}
	if semana[0].Formato != "1:1" || semana[1].Formato != "4:5" || semana[2].Formato != "9:16" {
		t.Fatalf("rodízio de formatos: %+v", semana)
	}
	outra := CalendarioSemanal(PerfilDemo.Pilares, sementeDemo)
	if semana[3] != outra[3] {
		t.Fatal("calendário não determinístico")
	}
}

func TestLegendaComSemente(t *testing.T) {
	a, err := GerarLegenda("dicas", sementeDemo)
	if err != nil || len(a.Hashtags) != 3 || a.Texto == "" {
		t.Fatalf("legenda: %+v err=%v", a, err)
	}
	b, _ := GerarLegenda("dicas", sementeDemo)
	if a.Texto != b.Texto || strings.Join(a.Hashtags, " ") != strings.Join(b.Hashtags, " ") {
		t.Fatal("legenda não determinística")
	}
	if _, err := GerarLegenda("inexistente", 1); err == nil {
		t.Fatal("tema inválido deveria falhar")
	}
	if len(Temas()) != 5 {
		t.Fatalf("banco deveria ter 5 temas: %v", Temas())
	}
}

func TestDemoDeterministica(t *testing.T) {
	if RodarDemo() != RodarDemo() {
		t.Fatal("demo não determinística")
	}
	d := RodarDemo()
	for _, trecho := range []string{"Ateliê Aurora", "1:1", "4:5", "9:16", "calendário editorial", "legenda do tema"} {
		if !strings.Contains(d, trecho) {
			t.Fatalf("demo sem %q", trecho)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g := GraficoSVG()
	if g != GraficoSVG() || !strings.Contains(g, "grade de peças") || !strings.Contains(g, "domingo") {
		t.Fatal("gráfico inválido ou não determinístico")
	}
}
