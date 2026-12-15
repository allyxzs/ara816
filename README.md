# ARA 816 — Social Criativo

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo do ARA 816: polaroid colada com fita adesiva">

**Conteúdo visual para redes com identidade própria — recortado e colado na sua máquina.**

O Social Criativo é o agente da família ARA que monta as peças das suas
redes a partir da identidade do perfil (paleta + tipografia): gera artes
SVG nos formatos **1:1, 4:5 e 9:16** com quebra de texto e ajuste
automático de tamanho, confere o **contraste WCAG** do texto sobre o
fundo, planeja o **calendário editorial da semana** a partir dos pilares
de conteúdo e sugere **legendas e hashtags** de um banco local por tema.
Tudo determinístico e offline, só com a stdlib do Go — sem conta, sem
nuvem, sem CDN. A interface web é uma **mesa de colagem**: papel kraft,
recortes com borda rasgada, fita adesiva, polaroid torta e post-its da
semana.

![print da mesa de colagem](assets/print.png)

## O que ele faz

- **Artes SVG nos três formatos** — 1:1 (1080×1080, post quadrado),
  4:5 (1080×1350, post vertical) e 9:16 (1080×1920, stories/reels),
  com fundo e recortes decorativos nas cores da paleta, texto ajustado
  sem partir palavra ao meio e assinatura do perfil no rodapé.
- **Ajuste tipográfico automático** — procura o maior tamanho de fonte
  (160→28px) cujas linhas caibam na caixa da peça, com quebra por
  palavras e entrelinha de 1,18×.
- **Contraste WCAG de verdade** — luminância relativa sRGB e razão de
  contraste (1 a 21); a cor do texto é a de maior contraste entre as
  candidatas, classificada em AAA / AA / AA para texto grande / reprovado.
- **Calendário editorial semanal** — rodízio dos pilares pelos 7 dias,
  alternância de formatos e horário/tema sorteados por semente
  (mesma semente, mesma semana).
- **Banco de legendas e hashtags** — 5 temas (bastidores, dicas,
  depoimentos, ofertas, comunidade), escolha determinística por semente.

## Demo determinística

```console
$ ./bin/ara816 demo
ARA 816 — Social Criativo · demo determinística (offline)
perfil: Ateliê Aurora · paleta #173F35 #F4E9D8 #E76F51 #F2C14E #2A9D8F · fonte Georgia, 'Times New Roman', serif
pilares: Bastidores · Dicas práticas · Depoimentos · Ofertas

arte de exemplo: "Sua marca merece ser reconhecida de longe"
  1:1 1080x1080 (post quadrado do feed): fonte 124px, 4 linhas, texto #FFFFFF sobre #173F35, contraste 11.67:1 (AAA)
  4:5 1080x1350 (post vertical do feed): fonte 148px, 4 linhas, texto #FFFFFF sobre #173F35, contraste 11.67:1 (AAA)
  9:16 1080x1920 (stories e reels): fonte 148px, 4 linhas, texto #FFFFFF sobre #173F35, contraste 11.67:1 (AAA)

calendário editorial da semana (semente 816):
  segunda  12:15  Bastidores       formato 1:1  tema ofertas
  terça    20:00  Dicas práticas   formato 4:5  tema comunidade
  quarta   18:45  Depoimentos      formato 9:16 tema bastidores
  quinta   20:00  Ofertas          formato 1:1  tema ofertas
  sexta    07:30  Bastidores       formato 4:5  tema ofertas
  sábado   18:45  Dicas práticas   formato 9:16 tema depoimentos
  domingo  18:45  Depoimentos      formato 1:1  tema bastidores

legenda do tema "dicas" (semente 816):
  Antes de publicar, confira: dá para ler de longe? A cor conversa com a marca? Então vai.
  #design #identidadevisual #dicasdeconteudo
```

A grade da semana, gerada pelo próprio código (`./bin/ara816 grafico`),
com cada peça na proporção do seu formato:

![grade de formatos e peças da semana](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+ (o lançador compila na primeira chamada).

```bash
./bin/ara816 demo                                   # demo offline
./bin/ara816 arte "Sua frase aqui" --formato 4:5    # gera arte-4x5.svg
./bin/ara816 arte "Sua frase" --formato 9:16 --saida stories.svg
./bin/ara816 arte "Sua frase" --perfil exemplo/perfil.json
./bin/ara816 calendario --semente 42                # semana editorial
./bin/ara816 legenda --tema bastidores              # legenda + hashtags
./bin/ara816 serve                                  # mesa de colagem web
./bin/ara816 grafico                                # assets/grafico.svg
./bin/ara816 --help
```

O perfil é um JSON simples (`exemplo/perfil.json`): `nome`, `paleta`
(a primeira cor é o fundo), `fonte` (font-family do SVG) e `pilares`.

## Interface web — a mesa de colagem

```bash
./bin/ara816 serve        # http://127.0.0.1:8160 (só localhost)
```

Sobre o papel kraft: o recorte rasgado do título com as amostras da
paleta coladas, a **polaroid** da peça (gira e endireita ao passar o
mouse), o recorte de edição com texto, formatos para escolher e o botão
“recortar e colar”, o selo carimbado com fonte/linhas/contraste, a
legenda sugerida e os **post-its da semana** com fita adesiva. Sem CDN,
sem fonte externa: HTML/CSS/JS inline servidos pelo próprio binário.

## API JSON (local)

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara816","versao":"1.0.0"}` |
| `GET /api/demo` | perfil, artes dos 3 formatos, calendário e legenda da demo |
| `GET /api/arte?texto=…&formato=4:5` | o SVG da peça (`image/svg+xml`) |
| `GET /api/analise?texto=…&formato=4:5` | metadados: fonte, linhas, cores, contraste, nível |
| `GET /api/calendario?semente=816` | os 7 dias editoriais |
| `GET /api/legenda?tema=dicas&semente=816` | legenda e 3 hashtags |

## Testes

```bash
make test    # go vet + go test ./... (10 testes)
make check   # testes + grafico byte a byte + demo
```

Os testes cobrem formatos, contraste WCAG (preto/branco = 21:1), quebra
de texto, ajuste de fonte, determinismo da arte/calendário/legenda/demo/
gráfico e as rotas do servidor (health, página, arte, calendário, legenda).

## Privacidade

Local e privado, como toda a família 8xx: o servidor escuta só em
`127.0.0.1:8160`, nenhuma arte, legenda ou calendário sai da máquina e
não há dependência externa — só a biblioteca padrão do Go.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
