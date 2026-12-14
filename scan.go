// Leitura dos fatos no disco local. Somente leitura, sem rede:
// arquivos da pasta indicada e, para a atividade, o Git local
// (comandos de leitura do próprio repositório — nunca fetch/pull).
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	maxArquivosVarredura = 8000
	maxProfundidade      = 6
	maxLeituraBytes      = 512 << 10
)

var pastasIgnoradas = map[string]bool{
	".git": true, "node_modules": true, "vendor": true,
	"__pycache__": true, ".venv": true, "venv": true,
	"dist": true, "build": true, "target": true, ".next": true,
}

// Observar lê os fatos de uma pasta local e devolve o relatório.
func Observar(pasta string) (Relatorio, error) {
	info, err := os.Stat(pasta)
	if err != nil {
		return Relatorio{}, fmt.Errorf("pasta não encontrada: %s", pasta)
	}
	if !info.IsDir() {
		return Relatorio{}, fmt.Errorf("não é uma pasta: %s", pasta)
	}
	abs, err := filepath.Abs(pasta)
	if err != nil {
		abs = pasta
	}
	f := Fatos{Projeto: filepath.Base(abs), GitUltimoDias: -1}
	lerReadme(abs, &f)
	lerLicenca(abs, &f)
	lerChangelog(abs, &f)
	lerCI(abs, &f)
	contarTestes(abs, &f)
	lerGit(abs, &f, time.Now())
	return Avaliar(f, abs, "sinais lidos do disco local (sem rede)"), nil
}

// primeiroArquivo devolve o primeiro nome existente entre candidatos.
func primeiroArquivo(dir string, candidatos []string) (string, []byte, bool) {
	for _, nome := range candidatos {
		dados, err := lerLimitado(filepath.Join(dir, nome))
		if err == nil {
			return nome, dados, true
		}
	}
	return "", nil, false
}

func lerLimitado(caminho string) ([]byte, error) {
	arq, err := os.Open(caminho)
	if err != nil {
		return nil, err
	}
	defer arq.Close()
	buf := make([]byte, maxLeituraBytes)
	n, _ := arq.Read(buf)
	// Tamanho real para o README não ficar truncado na evidência.
	if st, err := arq.Stat(); err == nil && st.Size() > int64(n) {
		return append(buf[:n], make([]byte, 0)...), nil
	}
	return buf[:n], nil
}

func tamanhoArquivo(caminho string) int {
	if st, err := os.Stat(caminho); err == nil {
		return int(st.Size())
	}
	return 0
}

var (
	reTitulo     = regexp.MustCompile(`(?mi)(^#\s+\S|<h1[\s>])`)
	reUso        = regexp.MustCompile(`(?i)(como rodar|como usar|instala|getting started|usage|quick ?start|uso\b)`)
	reImagem     = regexp.MustCompile(`(!\[|<img|img\.shields\.io)`)
	reCopyright  = regexp.MustCompile(`(?i)copyright[^0-9]{0,12}(19|20)\d\d`)
	reVersaoData = regexp.MustCompile(`(\b\d+\.\d+\.\d+\b|\b(19|20)\d\d-\d\d-\d\d\b)`)
	reEntrada    = regexp.MustCompile(`(?m)^##\s+\S`)
)

func lerReadme(dir string, f *Fatos) {
	nome, dados, ok := primeiroArquivo(dir, []string{
		"README.md", "README", "README.txt", "README.rst", "Readme.md", "readme.md",
	})
	if !ok {
		return
	}
	texto := string(dados)
	f.ReadmeExiste = true
	f.ReadmeArquivo = nome
	f.ReadmeBytes = tamanhoArquivo(filepath.Join(dir, nome))
	f.ReadmeTitulo = reTitulo.MatchString(texto)
	f.ReadmeUso = reUso.MatchString(texto)
	f.ReadmeImagem = reImagem.MatchString(texto)
}

func lerLicenca(dir string, f *Fatos) {
	nome, dados, ok := primeiroArquivo(dir, []string{
		"LICENSE", "LICENSE.md", "LICENSE.txt", "LICENCE", "COPYING", "LICENSE-MIT",
	})
	if !ok {
		return
	}
	texto := string(dados)
	f.LicencaExiste = true
	f.LicencaArquivo = nome
	f.LicencaTipo = reconhecerLicenca(texto)
	f.LicencaCopyright = reCopyright.MatchString(texto)
}

func reconhecerLicenca(texto string) string {
	t := strings.ToLower(texto)
	switch {
	case strings.Contains(t, "mit license") || strings.Contains(t, "permission is hereby granted, free of charge"):
		return "MIT"
	case strings.Contains(t, "apache license"):
		return "Apache-2.0"
	case strings.Contains(t, "gnu general public license"):
		return "GPL"
	case strings.Contains(t, "gnu lesser general public license"):
		return "LGPL"
	case strings.Contains(t, "mozilla public license"):
		return "MPL-2.0"
	case strings.Contains(t, "redistribution and use in source and binary forms"):
		return "BSD"
	case strings.Contains(t, "the unlicense") || strings.Contains(t, "this is free and unencumbered software"):
		return "Unlicense"
	case strings.Contains(t, "isc license"):
		return "ISC"
	default:
		return ""
	}
}

func lerChangelog(dir string, f *Fatos) {
	nome, dados, ok := primeiroArquivo(dir, []string{
		"CHANGELOG.md", "CHANGELOG", "CHANGELOG.txt", "HISTORY.md", "CHANGES.md", "NEWS.md",
	})
	if !ok {
		return
	}
	texto := string(dados)
	f.ChangelogExiste = true
	f.ChangelogArquivo = nome
	f.ChangelogVersao = reVersaoData.MatchString(texto)
	f.ChangelogEntradas = len(reEntrada.FindAllString(texto, -1))
}

func lerCI(dir string, f *Fatos) {
	pasta := filepath.Join(dir, ".github", "workflows")
	entradas, err := os.ReadDir(pasta)
	if err != nil {
		// Alternativas locais simples também contam como CI declarado.
		for _, nome := range []string{".gitlab-ci.yml", ".travis.yml", "Jenkinsfile", ".circleci/config.yml"} {
			if dados, err := lerLimitado(filepath.Join(dir, nome)); err == nil {
				f.CIExiste = true
				f.CIArquivos = []string{nome}
				analisarCI(string(dados), f)
				return
			}
		}
		return
	}
	var nomes []string
	for _, e := range entradas {
		if e.IsDir() {
			continue
		}
		n := e.Name()
		if strings.HasSuffix(n, ".yml") || strings.HasSuffix(n, ".yaml") {
			nomes = append(nomes, n)
		}
	}
	sort.Strings(nomes)
	if len(nomes) == 0 {
		return
	}
	f.CIExiste = true
	f.CIArquivos = nomes
	for _, n := range nomes {
		if dados, err := lerLimitado(filepath.Join(pasta, n)); err == nil {
			analisarCI(string(dados), f)
		}
	}
}

var rePassoTeste = regexp.MustCompile(`(?i)(go test|pytest|npm (run )?test|yarn test|cargo test|make test|mvn test|gradle test|rspec|phpunit|ctest|go vet|go build|cargo build|npm run build)`)

func analisarCI(texto string, f *Fatos) {
	t := strings.ToLower(texto)
	if strings.Contains(t, "push") || strings.Contains(t, "pull_request") {
		f.CIGatilho = true
	}
	if rePassoTeste.MatchString(texto) {
		f.CITeste = true
	}
}

// ehArquivoTeste reconhece convenções comuns de nome de teste.
func ehArquivoTeste(nome string) bool {
	n := strings.ToLower(nome)
	switch {
	case strings.HasSuffix(n, "_test.go"),
		strings.HasSuffix(n, "_test.py"), strings.HasPrefix(n, "test_") && strings.HasSuffix(n, ".py"),
		strings.HasSuffix(n, ".test.js"), strings.HasSuffix(n, ".test.ts"),
		strings.HasSuffix(n, ".test.jsx"), strings.HasSuffix(n, ".test.tsx"),
		strings.HasSuffix(n, ".spec.js"), strings.HasSuffix(n, ".spec.ts"),
		strings.HasSuffix(n, "_spec.rb"), strings.HasSuffix(n, "_test.rb"),
		strings.HasSuffix(n, "test.java"), strings.HasSuffix(n, "tests.java"),
		strings.HasSuffix(n, "_test.rs"), strings.HasSuffix(n, "_test.exs"),
		strings.HasSuffix(n, "_test.lua"), strings.HasSuffix(n, "_test.sh"):
		return true
	}
	return false
}

func contarTestes(dir string, f *Fatos) {
	contagem := 0
	var exemplos []string
	_ = filepath.WalkDir(dir, func(caminho string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, caminho)
		profundidade := strings.Count(rel, string(filepath.Separator))
		if d.IsDir() {
			if caminho != dir && (pastasIgnoradas[d.Name()] || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			if profundidade >= maxProfundidade {
				return filepath.SkipDir
			}
			return nil
		}
		contagem++
		if contagem > maxArquivosVarredura {
			return filepath.SkipAll
		}
		if ehArquivoTeste(d.Name()) {
			f.ArquivosTeste++
			if len(exemplos) < 3 {
				exemplos = append(exemplos, rel)
			}
		}
		return nil
	})
	sort.Strings(exemplos)
	f.ExemplosTeste = exemplos
}

// lerGit usa apenas comandos locais de leitura do Git. Se o Git não
// estiver instalado ou a pasta não for um repositório, o sinal fica
// zerado com a evidência correspondente — sem tentar rede alguma.
func lerGit(dir string, f *Fatos, agora time.Time) {
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		f.GitDetalhe = "sem pasta .git na raiz observada"
		return
	}
	f.GitRepo = true
	if saida, ok := gitLocal(dir, "rev-list", "--count", "HEAD"); ok {
		if n, err := strconv.Atoi(strings.TrimSpace(saida)); err == nil {
			f.GitCommits = n
		}
	}
	if saida, ok := gitLocal(dir, "log", "-1", "--format=%ct"); ok {
		if ts, err := strconv.ParseInt(strings.TrimSpace(saida), 10, 64); err == nil {
			dias := int(agora.Sub(time.Unix(ts, 0)).Hours() / 24)
			if dias < 0 {
				dias = 0
			}
			f.GitUltimoDias = dias
		}
	}
	if saida, ok := gitLocal(dir, "status", "--porcelain"); ok {
		f.GitLimpo = strings.TrimSpace(saida) == ""
	}
}

func gitLocal(dir string, args ...string) (string, bool) {
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	// Ambiente sem interatividade: nada de prompt, nada de rede.
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_CONFIG_NOSYSTEM=1")
	saida, err := cmd.Output()
	if err != nil {
		return "", false
	}
	return string(saida), true
}
