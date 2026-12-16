package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func escreverJSON(w http.ResponseWriter, codigo int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(v)
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pagina)
	})
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara271", "porta": porta,
		})
	})
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, demo())
	})
	mux.HandleFunc("POST /api/analisar", func(w http.ResponseWriter, r *http.Request) {
		var e Entrada
		if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido: " + err.Error()})
			return
		}
		rel, err := analisar(e)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, rel)
	})
	return mux
}

func servir() error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 271 Diversidade & Pertencimento em http://%s (Ctrl+C para parar)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
