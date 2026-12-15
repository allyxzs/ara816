package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServidorRotas(t *testing.T) {
	srv := httptest.NewServer(NovoMux())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v %v", resp, err)
	}
	var health map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil || health["ok"] != true || health["agente"] != "ara816" {
		t.Fatalf("health json: %v err=%v", health, err)
	}

	resp, err = http.Get(srv.URL + "/")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("raiz: %v %v", resp, err)
	}
	corpo := make([]byte, 200000)
	n, _ := resp.Body.Read(corpo)
	pagina := string(corpo[:n])
	if !strings.Contains(pagina, "mesa de colagem") || !strings.Contains(pagina, "polaroid") {
		t.Fatal("página sem a mesa de colagem")
	}

	resp, err = http.Get(srv.URL + "/api/arte?texto=Oi&formato=9:16")
	if err != nil || resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), "image/svg+xml") {
		t.Fatalf("arte: %v %v", resp, err)
	}
	resp, _ = http.Get(srv.URL + "/api/arte?formato=3:2")
	if resp.StatusCode != 400 {
		t.Fatalf("formato inválido deveria dar 400, deu %d", resp.StatusCode)
	}

	resp, err = http.Get(srv.URL + "/api/calendario")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("calendário: %v %v", resp, err)
	}
	var semana []DiaEditorial
	if err := json.NewDecoder(resp.Body).Decode(&semana); err != nil || len(semana) != 7 {
		t.Fatalf("calendário json: %v err=%v", semana, err)
	}

	resp, err = http.Get(srv.URL + "/api/legenda?tema=bastidores&semente=7")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("legenda: %v %v", resp, err)
	}
	var leg Legenda
	if err := json.NewDecoder(resp.Body).Decode(&leg); err != nil || len(leg.Hashtags) != 3 {
		t.Fatalf("legenda json: %+v err=%v", leg, err)
	}
}
