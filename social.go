// social.go — núcleo do ARA 816 Social Criativo.
//
// Gera artes SVG nos formatos de rede social a partir de uma identidade
// (paleta + tipografia), com quebra de texto e ajuste automático de
// tamanho, verificação de contraste WCAG, calendário editorial semanal
// a partir de pilares de conteúdo e banco de legendas/hashtags por tema.
// Tudo determinístico e offline: mesma entrada, mesma saída, byte a byte.
package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode/utf8"
)

// Perfil é a identidade visual de uma conta.
type Perfil struct {
	Nome    string   `json:"nome"`
	Paleta  []string `json:"paleta"`  // cores hex #RRGGBB; a 1ª é o fundo
	Fonte   string   `json:"fonte"`   // família tipográfica (font-family do SVG)
	Pilares []string `json:"pilares"` // pilares de conteúdo
}

// Formato é um tamanho de peça de rede social, em pixels.
type Formato struct {
	Nome    string `json:"nome"`
	Largura int    `json:"largura"`
	Altura  int    `json:"altura"`
	Uso     string `json:"uso"`
}

// Formatos suportados, na ordem de apresentação.
var Formatos = []Formato{
	{"1:1", 1080, 1080, "post quadrado do feed"},
	{"4:5", 1080, 1350, "post vertical do feed"},
	{"9:16", 1080, 1920, "stories e reels"},
}

// BuscarFormato devolve o formato pelo nome ("1:1", "4:5", "9:16").
func BuscarFormato(nome string) (Formato, error) {
	for _, f := range Formatos {
		if f.Nome == nome {
			return f, nil
		}
	}
	return Formato{}, fmt.Errorf("formato desconhecido %q (use 1:1, 4:5 ou 9:16)", nome)
}

// --- cor e contraste WCAG -------------------------------------------------

func parseHex(cor string) (r, g, b int, err error) {
	c := strings.TrimPrefix(strings.TrimSpace(cor), "#")
	if len(c) != 6 {
		return 0, 0, 0, fmt.Errorf("cor inválida %q (esperado #RRGGBB)", cor)
	}
	var v int
	if _, err := fmt.Sscanf(c, "%06x", &v); err != nil {
		return 0, 0, 0, fmt.Errorf("cor inválida %q (esperado #RRGGBB)", cor)
	}
	return v >> 16 & 0xff, v >> 8 & 0xff, v & 0xff, nil
}

// LuminanciaRelativa segue a fórmula WCAG 2.x (sRGB linearizado).
func LuminanciaRelativa(cor string) (float64, error) {
	r, g, b, err := parseHex(cor)
	if err != nil {
		return 0, err
	}
	canal := func(v int) float64 {
		s := float64(v) / 255
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*canal(r) + 0.7152*canal(g) + 0.0722*canal(b), nil
}

// Contraste devolve a razão de contraste WCAG entre duas cores (1 a 21).
func Contraste(a, b string) (float64, error) {
	la, err := LuminanciaRelativa(a)
	if err != nil {
		return 0, err
	}
	lb, err := LuminanciaRelativa(b)
	if err != nil {
		return 0, err
	}
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05), nil
}

// NivelWCAG classifica a razão: AAA, AA, AA grande ou reprovado.
func NivelWCAG(razao float64) string {
	switch {
	case razao >= 7:
		return "AAA"
	case razao >= 4.5:
		return "AA"
	case razao >= 3:
		return "AA para texto grande"
	default:
		return "reprovado"
	}
}

// MelhorTexto escolhe, entre candidatas, a cor de maior contraste sobre o fundo.
func MelhorTexto(fundo string, candidatas []string) (string, float64) {
	melhor, melhorRazao := "#FFFFFF", 0.0
	for _, c := range candidatas {
		if r, err := Contraste(c, fundo); err == nil && r > melhorRazao {
			melhor, melhorRazao = c, r
		}
	}
	return melhor, melhorRazao
}

// --- texto: quebra e ajuste de tamanho ------------------------------------

// QuebrarTexto quebra o texto em linhas de no máximo maxRunes caracteres,
// respeitando palavras (palavra maior que o limite é cortada).
func QuebrarTexto(texto string, maxRunes int) []string {
	if maxRunes < 1 {
		maxRunes = 1
	}
	var linhas []string
	atual := ""
	flush := func() {
		if atual != "" {
			linhas = append(linhas, atual)
			atual = ""
		}
	}
	for _, palavra := range strings.Fields(texto) {
		for utf8.RuneCountInString(palavra) > maxRunes {
			flush()
			r := []rune(palavra)
			linhas = append(linhas, string(r[:maxRunes]))
			palavra = string(r[maxRunes:])
		}
		switch {
		case atual == "":
			atual = palavra
		case utf8.RuneCountInString(atual)+1+utf8.RuneCountInString(palavra) <= maxRunes:
			atual += " " + palavra
		default:
			flush()
			atual = palavra
		}
	}
	flush()
	if len(linhas) == 0 {
		return []string{""}
	}
	return linhas
}

// Ajuste é o resultado do encaixe do texto na caixa da arte.
type Ajuste struct {
	Tamanho int      `json:"tamanho"` // font-size em px
	Linhas  []string `json:"linhas"`
}

// AjustarFonte procura o maior tamanho (de 160 a 28, passo 4) cujas linhas
// caibam na caixa: largura útil com avanço médio de 0,52×tamanho por
// caractere e altura com entrelinha de 1,18×tamanho.
func AjustarFonte(texto string, larguraCaixa, alturaCaixa int) Ajuste {
	maiorPalavra := 0
	for _, p := range strings.Fields(texto) {
		if n := utf8.RuneCountInString(p); n > maiorPalavra {
			maiorPalavra = n
		}
	}
	for tamanho := 160; tamanho >= 28; tamanho -= 4 {
		maxRunes := int(float64(larguraCaixa) / (0.52 * float64(tamanho)))
		if maxRunes < maiorPalavra {
			continue // nunca partir uma palavra ao meio
		}
		linhas := QuebrarTexto(texto, maxRunes)
		if float64(len(linhas))*1.18*float64(tamanho) <= float64(alturaCaixa) {
			return Ajuste{tamanho, linhas}
		}
	}
	maxRunes := int(float64(larguraCaixa) / (0.52 * 28))
	return Ajuste{28, QuebrarTexto(texto, maxRunes)}
}

// --- arte SVG --------------------------------------------------------------

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

// Arte é uma peça gerada, com os metadados da decisão tipográfica.
type Arte struct {
	Formato   Formato `json:"formato"`
	Texto     string  `json:"texto"`
	CorFundo  string  `json:"corFundo"`
	CorTexto  string  `json:"corTexto"`
	Contraste float64 `json:"contraste"`
	Nivel     string  `json:"nivel"`
	Ajuste    Ajuste  `json:"ajuste"`
	SVG       string  `json:"-"`
}

// GerarArte monta o SVG da peça: fundo da paleta, recortes decorativos nas
// outras cores, texto central ajustado e assinatura do perfil no rodapé.
func GerarArte(p Perfil, texto, nomeFormato string) (Arte, error) {
	f, err := BuscarFormato(nomeFormato)
	if err != nil {
		return Arte{}, err
	}
	if len(p.Paleta) == 0 {
		return Arte{}, fmt.Errorf("perfil sem paleta")
	}
	fundo := p.Paleta[0]
	candidatas := append([]string{"#FFFFFF", "#111111"}, p.Paleta[1:]...)
	corTexto, razao := MelhorTexto(fundo, candidatas)
	margem := f.Largura / 10
	ajuste := AjustarFonte(texto, f.Largura-2*margem, f.Altura*55/100)

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n",
		f.Largura, f.Altura, f.Largura, f.Altura)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="%s"/>`+"\n", f.Largura, f.Altura, fundo)
	// Recortes decorativos: círculos e faixa nas demais cores da paleta.
	for i, cor := range p.Paleta[1:] {
		cx := f.Largura - 90 - i*150
		cy := 110 + i*60
		raio := 150 - i*28
		if raio < 40 {
			raio = 40
		}
		fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="%d" fill="%s" opacity="0.85"/>`+"\n", cx, cy, raio, cor)
	}
	acento := fundo
	if len(p.Paleta) > 2 {
		acento = p.Paleta[2]
	}
	fmt.Fprintf(&b, `<rect x="%d" y="%d" width="180" height="14" fill="%s"/>`+"\n",
		margem, f.Altura/2-ajuste.Tamanho*len(ajuste.Linhas)/2-70, acento)
	// Texto principal, centrado verticalmente.
	alturaBloco := float64(len(ajuste.Linhas)) * 1.18 * float64(ajuste.Tamanho)
	y0 := float64(f.Altura)/2 - alturaBloco/2 + float64(ajuste.Tamanho)*0.85
	fmt.Fprintf(&b, `<text x="%d" y="%.0f" font-family="%s" font-size="%d" font-weight="bold" fill="%s">`+"\n",
		margem, y0, escaparXML(p.Fonte), ajuste.Tamanho, corTexto)
	for i, linha := range ajuste.Linhas {
		dy := "0"
		if i > 0 {
			dy = fmt.Sprintf("%.0f", 1.18*float64(ajuste.Tamanho))
		}
		fmt.Fprintf(&b, `<tspan x="%d" dy="%s">%s</tspan>`+"\n", margem, dy, escaparXML(linha))
	}
	b.WriteString("</text>\n")
	fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="%s" font-size="40" fill="%s">%s</text>`+"\n",
		margem, f.Altura-80, escaparXML(p.Fonte), corTexto, escaparXML(p.Nome))
	b.WriteString("</svg>\n")
	return Arte{f, texto, fundo, corTexto, razao, NivelWCAG(razao), ajuste, b.String()}, nil
}

// --- calendário editorial --------------------------------------------------

// DiaEditorial é uma peça planejada da semana.
type DiaEditorial struct {
	Dia     string `json:"dia"`
	Pilar   string `json:"pilar"`
	Formato string `json:"formato"`
	Horario string `json:"horario"`
	Tema    string `json:"tema"`
}

var diasSemana = []string{"segunda", "terça", "quarta", "quinta", "sexta", "sábado", "domingo"}
var horarios = []string{"07:30", "12:15", "18:45", "20:00"}

// rng determinístico (LCG) para escolhas com semente.
type rng struct{ estado uint64 }

func novoRNG(semente int64) *rng { return &rng{uint64(semente)*2654435761 + 97} }
func (r *rng) proximo(n int) int {
	r.estado = r.estado*6364136223846793005 + 1442695040888963407
	return int((r.estado >> 33) % uint64(n))
}

// CalendarioSemanal distribui os pilares pelos 7 dias (rodízio), alterna
// formatos e sorteia horário/tema com a semente — sempre o mesmo resultado.
func CalendarioSemanal(pilares []string, semente int64) []DiaEditorial {
	if len(pilares) == 0 {
		pilares = []string{"Conteúdo"}
	}
	r := novoRNG(semente)
	temas := Temas()
	semana := make([]DiaEditorial, 7)
	for i, dia := range diasSemana {
		semana[i] = DiaEditorial{
			Dia:     dia,
			Pilar:   pilares[i%len(pilares)],
			Formato: Formatos[i%len(Formatos)].Nome,
			Horario: horarios[r.proximo(len(horarios))],
			Tema:    temas[r.proximo(len(temas))],
		}
	}
	return semana
}

// --- banco de legendas e hashtags ------------------------------------------

type entradaBanco struct {
	Legendas []string
	Tags     []string
}

var banco = map[string]entradaBanco{
	"bastidores": {
		[]string{
			"Por trás da peça pronta tem mesa bagunçada, café frio e muita tentativa. Hoje a gente mostra o processo sem filtro.",
			"O que ninguém vê: o rascunho, o erro e o recomeço. É aqui que a identidade nasce.",
		},
		[]string{"#bastidores", "#processocriativo", "#feitoamao", "#atelie"},
	},
	"dicas": {
		[]string{
			"Três ajustes pequenos que mudam qualquer post: contraste, respiro e uma ideia por peça. Salva para testar depois.",
			"Antes de publicar, confira: dá para ler de longe? A cor conversa com a marca? Então vai.",
		},
		[]string{"#dicasdeconteudo", "#design", "#socialmedia", "#identidadevisual"},
	},
	"depoimentos": {
		[]string{
			"Quem já passou por aqui conta melhor do que a gente. Obrigado pela confiança de sempre.",
			"História real, resultado real. É por isso que a gente capricha em cada detalhe.",
		},
		[]string{"#depoimento", "#clientesfelizes", "#confianca", "#comunidade"},
	},
	"ofertas": {
		[]string{
			"Janela aberta por poucos dias: condições especiais para quem acompanha a casa. Chama no direct.",
			"Semana de encomendas abertas. Vagas limitadas porque cada peça é feita uma a uma.",
		},
		[]string{"#encomendasabertas", "#feitosobmedida", "#pequenosnegocios", "#compredequemfaz"},
	},
	"comunidade": {
		[]string{
			"Pergunta do dia para quem acompanha: qual tema você quer ver por aqui na próxima semana?",
			"Vocês pediram, a gente ouviu. Conta nos comentários o que mais querem ver.",
		},
		[]string{"#comunidade", "#perguntadodia", "#vamosconversar", "#seguidores"},
	},
}

// Temas devolve os temas do banco, em ordem alfabética.
func Temas() []string {
	temas := make([]string, 0, len(banco))
	for t := range banco {
		temas = append(temas, t)
	}
	sort.Strings(temas)
	return temas
}

// Legenda é uma legenda pronta com suas hashtags.
type Legenda struct {
	Tema     string   `json:"tema"`
	Texto    string   `json:"texto"`
	Hashtags []string `json:"hashtags"`
}

// GerarLegenda escolhe legenda e subconjunto de hashtags pela semente.
func GerarLegenda(tema string, semente int64) (Legenda, error) {
	e, ok := banco[strings.ToLower(strings.TrimSpace(tema))]
	if !ok {
		return Legenda{}, fmt.Errorf("tema desconhecido %q (temas: %s)", tema, strings.Join(Temas(), ", "))
	}
	r := novoRNG(semente)
	texto := e.Legendas[r.proximo(len(e.Legendas))]
	// Embaralha cópia das tags com a semente e fica com 3.
	tags := append([]string(nil), e.Tags...)
	for i := len(tags) - 1; i > 0; i-- {
		j := r.proximo(i + 1)
		tags[i], tags[j] = tags[j], tags[i]
	}
	return Legenda{strings.ToLower(tema), texto, tags[:3]}, nil
}
