// main.go — CLI do ARA 816 Social Criativo.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 816 — Social Criativo
Conteúdo visual para redes com identidade própria, recortado e colado na sua máquina.

Uso:
  ara816 demo                          demonstração determinística (offline)
  ara816 arte "texto" --formato 4:5    gera a arte SVG (1:1, 4:5 ou 9:16)
                                       [--saida arte.svg] [--perfil perfil.json]
  ara816 calendario [--semente 816]    calendário editorial da semana
  ara816 legenda --tema dicas          legenda + hashtags do banco local
  ara816 serve [porta]                 mesa de colagem em http://127.0.0.1:8160
  ara816 grafico [arquivo]             grade da semana em SVG
                                       (padrão: assets/grafico.svg)
  ara816 --version                     mostra a versão
  ara816 --help                        esta ajuda

Sem conta, sem nuvem, sem CDN: paleta, tipografia, contraste WCAG,
calendário e legendas são calculados localmente, só com a stdlib do Go.
`

func carregarPerfil(caminho string) (Perfil, error) {
	if caminho == "" {
		return PerfilDemo, nil
	}
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return Perfil{}, err
	}
	var p Perfil
	if err := json.Unmarshal(dados, &p); err != nil {
		return Perfil{}, fmt.Errorf("perfil inválido: %w", err)
	}
	if len(p.Paleta) == 0 || p.Nome == "" {
		return Perfil{}, fmt.Errorf("perfil precisa de nome e paleta")
	}
	return p, nil
}

func comandoArte(args []string, saida io.Writer) error {
	fs := flag.NewFlagSet("arte", flag.ContinueOnError)
	formato := fs.String("formato", "4:5", "formato da peça: 1:1, 4:5 ou 9:16")
	destino := fs.String("saida", "", "arquivo SVG de saída (padrão: arte-<formato>.svg)")
	perfilArq := fs.String("perfil", "", "JSON do perfil (padrão: Ateliê Aurora da demo)")
	fs.SetOutput(io.Discard)
	// O texto vem antes das flags: separa o primeiro argumento posicional.
	var texto string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		texto, args = args[0], args[1:]
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if texto == "" && fs.NArg() > 0 {
		texto = strings.Join(fs.Args(), " ")
	}
	if texto == "" {
		return fmt.Errorf(`informe o texto: ara816 arte "Sua frase" --formato 4:5`)
	}
	perfil, err := carregarPerfil(*perfilArq)
	if err != nil {
		return err
	}
	arte, err := GerarArte(perfil, texto, *formato)
	if err != nil {
		return err
	}
	nome := *destino
	if nome == "" {
		nome = "arte-" + strings.ReplaceAll(*formato, ":", "x") + ".svg"
	}
	if err := os.WriteFile(nome, []byte(arte.SVG), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(saida, "arte %s %dx%d gravada em %s\n", arte.Formato.Nome, arte.Formato.Largura, arte.Formato.Altura, nome)
	fmt.Fprintf(saida, "fonte %dpx em %d linhas · texto %s sobre %s · contraste %.2f:1 (%s)\n",
		arte.Ajuste.Tamanho, len(arte.Ajuste.Linhas), arte.CorTexto, arte.CorFundo, arte.Contraste, arte.Nivel)
	return nil
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	var err error
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 816 Social Criativo %s\n", versao)
	case "demo":
		fmt.Print(RodarDemo())
	case "arte":
		err = comandoArte(args[1:], os.Stdout)
	case "calendario":
		fs := flag.NewFlagSet("calendario", flag.ContinueOnError)
		semente := fs.Int64("semente", sementeDemo, "semente do calendário")
		fs.SetOutput(io.Discard)
		if err = fs.Parse(args[1:]); err == nil {
			for _, d := range CalendarioSemanal(PerfilDemo.Pilares, *semente) {
				fmt.Printf("%-8s %s  %-16s formato %-4s tema %s\n", d.Dia, d.Horario, d.Pilar, d.Formato, d.Tema)
			}
		}
	case "legenda":
		fs := flag.NewFlagSet("legenda", flag.ContinueOnError)
		tema := fs.String("tema", "dicas", "tema do banco: "+strings.Join(Temas(), ", "))
		semente := fs.Int64("semente", sementeDemo, "semente da escolha")
		fs.SetOutput(io.Discard)
		if err = fs.Parse(args[1:]); err == nil {
			var leg Legenda
			if leg, err = GerarLegenda(*tema, *semente); err == nil {
				fmt.Printf("%s\n%s\n", leg.Texto, strings.Join(leg.Hashtags, " "))
			}
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err = os.WriteFile(destino, []byte(GraficoSVG()), 0o644); err == nil {
			fmt.Printf("gráfico gravado em %s\n", destino)
		}
	case "serve", "servir":
		porta := 8160
		if len(args) > 1 {
			if _, e := fmt.Sscanf(args[1], "%d", &porta); e != nil || porta < 1 || porta > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
		}
		err = Servir(porta)
	default:
		fmt.Fprintln(os.Stderr, "erro: comando desconhecido:", args[0])
		io.WriteString(os.Stderr, ajuda)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
