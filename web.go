// web.go — servidor local do ARA 816 (só 127.0.0.1, sem rede externa).
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

func escreverJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

// NovoMux monta as rotas da mesa de colagem e da API JSON.
func NovoMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, PaginaHTML())
	})
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, map[string]any{"ok": true, "agente": "ara816", "versao": versao})
	})
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) {
		artes := make([]Arte, 0, len(Formatos))
		for _, f := range Formatos {
			a, _ := GerarArte(PerfilDemo, textoDemo, f.Nome)
			artes = append(artes, a)
		}
		leg, _ := GerarLegenda("dicas", sementeDemo)
		escreverJSON(w, map[string]any{
			"perfil": PerfilDemo, "texto": textoDemo, "artes": artes,
			"calendario": CalendarioSemanal(PerfilDemo.Pilares, sementeDemo),
			"legenda":    leg,
		})
	})
	// GET /api/arte?texto=...&formato=4:5 — devolve o SVG da peça.
	mux.HandleFunc("GET /api/arte", func(w http.ResponseWriter, r *http.Request) {
		texto := r.URL.Query().Get("texto")
		if texto == "" {
			texto = textoDemo
		}
		formato := r.URL.Query().Get("formato")
		if formato == "" {
			formato = "4:5"
		}
		arte, err := GerarArte(PerfilDemo, texto, formato)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
		fmt.Fprint(w, arte.SVG)
	})
	// GET /api/analise?texto=...&formato=4:5 — metadados (fonte, contraste).
	mux.HandleFunc("GET /api/analise", func(w http.ResponseWriter, r *http.Request) {
		texto := r.URL.Query().Get("texto")
		if texto == "" {
			texto = textoDemo
		}
		formato := r.URL.Query().Get("formato")
		if formato == "" {
			formato = "4:5"
		}
		arte, err := GerarArte(PerfilDemo, texto, formato)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		escreverJSON(w, arte)
	})
	mux.HandleFunc("GET /api/calendario", func(w http.ResponseWriter, r *http.Request) {
		semente := int64(sementeDemo)
		if s := r.URL.Query().Get("semente"); s != "" {
			if v, err := strconv.ParseInt(s, 10, 64); err == nil {
				semente = v
			}
		}
		escreverJSON(w, CalendarioSemanal(PerfilDemo.Pilares, semente))
	})
	mux.HandleFunc("GET /api/legenda", func(w http.ResponseWriter, r *http.Request) {
		tema := r.URL.Query().Get("tema")
		if tema == "" {
			tema = "dicas"
		}
		semente := int64(sementeDemo)
		if s := r.URL.Query().Get("semente"); s != "" {
			if v, err := strconv.ParseInt(s, 10, 64); err == nil {
				semente = v
			}
		}
		leg, err := GerarLegenda(tema, semente)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		escreverJSON(w, leg)
	})
	return mux
}

// Servir sobe a mesa de colagem só em localhost.
func Servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 816 Social Criativo — mesa de colagem em http://%s (Ctrl+C para sair)\n", endereco)
	return http.ListenAndServe(endereco, NovoMux())
}
