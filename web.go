package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const port = 20880

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, pageHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara2088", "porta": port})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		sum, _ := Analyze(demoApplications)
		writeJSON(w, 200, sum)
	})
	mux.HandleFunc("/api/atlas", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		var payload struct {
			Applications []Application `json:"applications"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&payload); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		sum, err := Analyze(payload.Applications)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, sum)
	})
	return mux
}

func serve() error {
	fmt.Printf("ARA 2088 at http://127.0.0.1:%d\n", port)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), handler())
}
