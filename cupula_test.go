package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func sinalPorID(t *testing.T, rel Relatorio, id string) Sinal {
	t.Helper()
	for _, s := range rel.Sinais {
		if s.ID == id {
			return s
		}
	}
	t.Fatalf("sinal %q não encontrado", id)
	return Sinal{}
}

// Valores-âncora da demo determinística.
func TestDemoAncora(t *testing.T) {
	rel := RelatorioDemo()
	if rel.Nota != 89.5 {
		t.Errorf("nota da demo = %v, esperado 89.5", rel.Nota)
	}
	if rel.Conceito != "Saudável" {
		t.Errorf("conceito = %q, esperado Saudável", rel.Conceito)
	}
	esperados := map[string]float64{
		"readme": 100, "testes": 75, "ci": 100,
		"licenca": 100, "changelog": 85, "git": 80,
	}
	for id, nota := range esperados {
		if got := sinalPorID(t, rel, id).Nota; got != nota {
			t.Errorf("sinal %s = %v, esperado %v", id, got, nota)
		}
	}
	contribuicoes := map[string]float64{
		"readme": 20, "testes": 15, "ci": 15,
		"licenca": 15, "changelog": 8.5, "git": 16,
	}
	for id, c := range contribuicoes {
		if got := sinalPorID(t, rel, id).Contribuicao; got != c {
			t.Errorf("contribuição %s = %v, esperado %v", id, got, c)
		}
	}
	if !strings.Contains(rel.Veredito, "Testes") {
		t.Errorf("veredito deveria apontar Testes (mais fraco): %q", rel.Veredito)
	}
}

func TestPesosSomamCem(t *testing.T) {
	soma := 0.0
	for _, s := range RelatorioDemo().Sinais {
		soma += s.Peso
	}
	if soma != 100 {
		t.Errorf("pesos somam %v, esperado 100", soma)
	}
}

func TestVerificacoesSomamNotaDoSinal(t *testing.T) {
	for _, s := range RelatorioDemo().Sinais {
		soma, teto := 0.0, 0.0
		for _, v := range s.Verificacoes {
			soma += v.Pontos
			teto += v.Maximo
			if v.Evidencia == "" {
				t.Errorf("%s/%s sem evidência", s.ID, v.Nome)
			}
		}
		if soma != s.Nota {
			t.Errorf("%s: verificações somam %v, nota %v", s.ID, soma, s.Nota)
		}
		if teto != 100 {
			t.Errorf("%s: tetos somam %v, esperado 100", s.ID, teto)
		}
	}
}

func TestProjetoVazioNotaZero(t *testing.T) {
	rel := Avaliar(Fatos{Projeto: "vazio", GitUltimoDias: -1}, "teste", "teste")
	if rel.Nota != 0 || rel.Conceito != "Crítico" {
		t.Errorf("vazio = %v/%q, esperado 0/Crítico", rel.Nota, rel.Conceito)
	}
}

func TestConceitos(t *testing.T) {
	casos := map[float64]string{100: "Excelente", 90: "Excelente", 89.9: "Saudável",
		75: "Saudável", 74.9: "Atenção", 50: "Atenção", 49.9: "Frágil",
		25: "Frágil", 24.9: "Crítico", 0: "Crítico"}
	for nota, esperado := range casos {
		if got := Conceito(nota); got != esperado {
			t.Errorf("Conceito(%v) = %q, esperado %q", nota, got, esperado)
		}
	}
}

func TestReconhecerLicenca(t *testing.T) {
	casos := map[string]string{
		"MIT License\n\nCopyright (c) 2026 alguém":          "MIT",
		"Apache License\nVersion 2.0":                       "Apache-2.0",
		"GNU GENERAL PUBLIC LICENSE\nVersion 3":             "GPL",
		"Redistribution and use in source and binary forms": "BSD",
		"todos os direitos reservados, sem licença":         "",
	}
	for texto, esperado := range casos {
		if got := reconhecerLicenca(texto); got != esperado {
			t.Errorf("reconhecerLicenca(%q) = %q, esperado %q", texto[:20], got, esperado)
		}
	}
}

func TestEhArquivoTeste(t *testing.T) {
	sim := []string{"cupula_test.go", "test_api.py", "api_test.py", "app.test.ts",
		"app.spec.js", "modelo_spec.rb", "ServicoTest.java", "nucleo_test.rs"}
	nao := []string{"main.go", "testes.go", "contest.py", "latest.js", "README.md"}
	for _, n := range sim {
		if !ehArquivoTeste(n) {
			t.Errorf("%s deveria ser teste", n)
		}
	}
	for _, n := range nao {
		if ehArquivoTeste(n) {
			t.Errorf("%s não deveria ser teste", n)
		}
	}
}

// Scan real numa pasta temporária montada pelo teste (sem rede).
func TestScanPastaReal(t *testing.T) {
	dir := t.TempDir()
	escrever := func(rel, conteudo string) {
		caminho := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	escrever("README.md", "# Projeto\n\n![logo](logo.png)\n\n## Como rodar\n\n"+strings.Repeat("texto de verdade. ", 40))
	escrever("LICENSE", "MIT License\n\nCopyright (c) 2026 allyxzs\n")
	escrever("CHANGELOG.md", "# Changelog\n\n## 1.0.0 — 2026-01-01\n\n- nasceu\n\n## 0.2.0\n\n- x\n\n## 0.1.0\n\n- y\n")
	escrever(".github/workflows/ci.yml", "name: CI\non: [push, pull_request]\njobs:\n  t:\n    steps:\n      - run: go test ./...\n")
	for _, n := range []string{"a_test.go", "b_test.go", "c_test.go", "d_test.go", "e_test.go"} {
		escrever(n, "package x\n")
	}
	escrever("node_modules/pacote/x_test.go", "package x\n") // deve ser ignorado

	rel, err := Observar(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := sinalPorID(t, rel, "readme").Nota; got != 100 {
		t.Errorf("readme = %v, esperado 100", got)
	}
	if got := sinalPorID(t, rel, "testes").Nota; got != 100 {
		t.Errorf("testes = %v, esperado 100 (5 arquivos, node_modules fora)", got)
	}
	if got := sinalPorID(t, rel, "ci").Nota; got != 100 {
		t.Errorf("ci = %v, esperado 100", got)
	}
	if got := sinalPorID(t, rel, "licenca").Nota; got != 100 {
		t.Errorf("licenca = %v, esperado 100", got)
	}
	if got := sinalPorID(t, rel, "changelog").Nota; got != 100 {
		t.Errorf("changelog = %v, esperado 100", got)
	}
	if got := sinalPorID(t, rel, "git").Nota; got != 0 {
		t.Errorf("git = %v, esperado 0 (sem repositório)", got)
	}
	// 20+20+15+15+10+0 = 80
	if rel.Nota != 80 {
		t.Errorf("nota = %v, esperado 80", rel.Nota)
	}
}

func TestScanErros(t *testing.T) {
	if _, err := Observar(filepath.Join(t.TempDir(), "nao-existe")); err == nil {
		t.Error("pasta inexistente deveria dar erro")
	}
	arq := filepath.Join(t.TempDir(), "arquivo.txt")
	if err := os.WriteFile(arq, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Observar(arq); err == nil {
		t.Error("arquivo no lugar de pasta deveria dar erro")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a := GraficoSVG(RelatorioDemo())
	b := GraficoSVG(RelatorioDemo())
	if a != b {
		t.Error("gráfico não é determinístico")
	}
	for _, trecho := range []string{"ARA 450", "89,5", "Vega", "Sirius", "sem rede"} {
		if !strings.Contains(a, trecho) {
			t.Errorf("gráfico sem %q", trecho)
		}
	}
	// byte a byte com o asset versionado, quando presente
	if dados, err := os.ReadFile(filepath.Join("assets", "grafico.svg")); err == nil {
		if string(dados) != a {
			t.Error("assets/grafico.svg difere do gráfico gerado (rode: ./bin/ara450 grafico)")
		}
	}
}

func pedir(t *testing.T, metodo, url, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, url, leitor)
	rec := httptest.NewRecorder()
	NovoHandler().ServeHTTP(rec, req)
	return rec
}

func TestAPIDemo(t *testing.T) {
	rec := pedir(t, "GET", "/api/demo", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var rel Relatorio
	if err := json.Unmarshal(rec.Body.Bytes(), &rel); err != nil {
		t.Fatal(err)
	}
	if rel.Nota != 89.5 || len(rel.Sinais) != 6 {
		t.Errorf("demo via API = %v com %d sinais", rel.Nota, len(rel.Sinais))
	}
}

func TestAPIScanPostEGet(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# X\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rec := pedir(t, "POST", "/api/scan", `{"path": "`+dir+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST scan status %d: %s", rec.Code, rec.Body.String())
	}
	rec = pedir(t, "GET", "/api/scan?path="+dir, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET scan status %d: %s", rec.Code, rec.Body.String())
	}
}

func TestAPIErros400404405(t *testing.T) {
	casos := []struct {
		metodo, url, corpo string
		esperado           int
	}{
		{"POST", "/api/scan", `{"path": ""}`, 400},
		{"POST", "/api/scan", `{json quebrado`, 400},
		{"GET", "/api/scan", "", 400},
		{"GET", "/api/scan?path=/nao/existe/mesmo", "", 400},
		{"GET", "/api/desconhecida", "", 404},
		{"GET", "/pagina-que-nao-existe", "", 404},
		{"POST", "/api/demo", "", 405},
		{"DELETE", "/api/scan", "", 405},
		{"POST", "/", "", 405},
	}
	for _, c := range casos {
		rec := pedir(t, c.metodo, c.url, c.corpo)
		if rec.Code != c.esperado {
			t.Errorf("%s %s = %d, esperado %d", c.metodo, c.url, rec.Code, c.esperado)
		}
		var corpo map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil || corpo["erro"] == "" {
			t.Errorf("%s %s: corpo de erro inválido: %s", c.metodo, c.url, rec.Body.String())
		}
	}
}

func TestPaginaObservatorio(t *testing.T) {
	rec := pedir(t, "GET", "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	html := rec.Body.String()
	for _, trecho := range []string{"Cúpula", "Carta celeste", "caderno de observação",
		"telescopio", "/api/demo", "127.0.0.1:4500"} {
		if !strings.Contains(html, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	if strings.Contains(html, "http://") && !strings.Contains(html, "http://www.w3.org/2000/svg") {
		t.Error("página referencia recurso externo")
	}
	if strings.Contains(html, "https://") {
		t.Error("página referencia CDN externo")
	}
}

func TestFmtNota(t *testing.T) {
	casos := map[float64]string{89.5: "89,5", 100: "100", 8.5: "8,5", 0: "0"}
	for entrada, esperado := range casos {
		if got := fmtNota(entrada); got != esperado {
			t.Errorf("fmtNota(%v) = %q, esperado %q", entrada, got, esperado)
		}
	}
}

func TestScanComGitLocal(t *testing.T) {
	dir := t.TempDir()
	rodar := func(args ...string) {
		cmd := execGit(dir, args...)
		if saida, err := cmd.CombinedOutput(); err != nil {
			t.Skipf("git indisponível para o teste: %v (%s)", err, saida)
		}
	}
	rodar("init", "-q")
	rodar("config", "user.email", "cupula@exemplo.local")
	rodar("config", "user.name", "Cúpula")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# X\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rodar("add", ".")
	rodar("commit", "-qm", "primeira observação")
	rel, err := Observar(dir)
	if err != nil {
		t.Fatal(err)
	}
	git := sinalPorID(t, rel, "git")
	// repo (25) + recente (30) + limpo (20) = 75; só 1 commit (< 10)
	if git.Nota != 75 {
		t.Errorf("git local = %v, esperado 75 (%+v)", git.Nota, git.Verificacoes)
	}
}

func TestDemoNaoDependeDoDisco(t *testing.T) {
	a, b := RelatorioDemo(), RelatorioDemo()
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	if string(ja) != string(jb) {
		t.Error("demo não é determinística")
	}
}

func TestExecutarComandosInvalidos(t *testing.T) {
	for _, args := range [][]string{
		{"desconhecido"}, {"scan"}, {"scan", "a", "b"},
		{"demo", "--sbom"}, {"serve", "--port", "99999"}, {"grafico", "a", "b"},
	} {
		if err := executar(args); err == nil {
			t.Errorf("executar(%v) deveria falhar", args)
		}
	}
	if err := executar([]string{"help"}); err != nil {
		t.Errorf("help falhou: %v", err)
	}
}

func execGit(dir string, args ...string) *exec.Cmd {
	return exec.Command("git", append([]string{"-C", dir}, args...)...)
}
