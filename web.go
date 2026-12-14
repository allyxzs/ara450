// Observatório web: servidor apenas em 127.0.0.1, API JSON com
// 200/400/404/405 e a interface-objeto (cúpula aberta, telescópio,
// carta celeste e caderno de observação). Sem CDN, fontes do sistema.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// Servir sobe o observatório somente no loopback.
func Servir(porta int) error {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", porta))
	if err != nil {
		return fmt.Errorf("não consegui abrir 127.0.0.1:%d: %w", porta, err)
	}
	fmt.Printf("🔭 ARA 450 Cúpula em http://127.0.0.1:%d (somente local, Ctrl+C para fechar a cúpula)\n", porta)
	srv := &http.Server{Handler: NovoHandler(), ReadHeaderTimeout: 5 * time.Second}
	return srv.Serve(ln)
}

// NovoHandler monta as rotas (testável sem abrir porta).
func NovoHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", pagina)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/scan", apiScan)
	mux.HandleFunc("/api/", apiNaoEncontrada)
	return mux
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, mensagem string) {
	escreverJSON(w, status, map[string]string{"erro": mensagem})
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		erroJSON(w, http.StatusMethodNotAllowed, "método não permitido: use GET")
		return
	}
	escreverJSON(w, http.StatusOK, RelatorioDemo())
}

func apiScan(w http.ResponseWriter, r *http.Request) {
	var pasta string
	switch r.Method {
	case http.MethodGet:
		pasta = strings.TrimSpace(r.URL.Query().Get("path"))
	case http.MethodPost:
		corpo, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
		if err != nil {
			erroJSON(w, http.StatusBadRequest, "corpo ilegível")
			return
		}
		var pedido struct {
			Path  string `json:"path"`
			Pasta string `json:"pasta"`
		}
		if err := json.Unmarshal(corpo, &pedido); err != nil {
			erroJSON(w, http.StatusBadRequest, "JSON inválido: esperado {\"path\": \"<pasta local>\"}")
			return
		}
		pasta = strings.TrimSpace(pedido.Path)
		if pasta == "" {
			pasta = strings.TrimSpace(pedido.Pasta)
		}
	default:
		w.Header().Set("Allow", "GET, POST")
		erroJSON(w, http.StatusMethodNotAllowed, "método não permitido: use GET ou POST")
		return
	}
	if pasta == "" {
		erroJSON(w, http.StatusBadRequest, "informe a pasta local: ?path=<pasta> ou {\"path\": \"<pasta>\"}")
		return
	}
	rel, err := Observar(pasta)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, rel)
}

func apiNaoEncontrada(w http.ResponseWriter, r *http.Request) {
	erroJSON(w, http.StatusNotFound, "rota não encontrada: "+r.URL.Path)
}

func pagina(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "página não encontrada: "+r.URL.Path)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		erroJSON(w, http.StatusMethodNotAllowed, "método não permitido: use GET")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, paginaHTML)
}
