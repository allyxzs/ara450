// ARA 450 Cúpula — observatório local da saúde do repositório.
// Slogan: "Cada sinal, uma estrela."
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const ajuda = `ARA 450 Cúpula — saúde do repositório por sinais locais
“Cada sinal, uma estrela.”

Uso:
  ./bin/ara450 demo [--json]        observa o repositório-exemplo embutido
  ./bin/ara450 scan <pasta> [--json]
                                    observa uma pasta local (só leitura)
  ./bin/ara450 serve [--port N]     observatório web em 127.0.0.1:4500
  ./bin/ara450 grafico [arquivo]    regenera o gráfico SVG (padrão: assets/grafico.svg)
  ./bin/ara450 help                 esta ajuda

Sinais e pesos (nota 0–100, explicável item a item):
  README 20 · Testes 20 · CI 15 · Licença 15 · Changelog 10 · Git local 20

100% local e privado: lê apenas arquivos da pasta indicada e o
histórico Git local. Nunca consulta GitHub nem qualquer rede.
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "ara450:", err)
		os.Exit(2)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Print(ajuda)
		return nil
	case "demo":
		jsonSaida, resto, err := extrairJSON(args[1:])
		if err != nil {
			return err
		}
		if len(resto) > 0 {
			return fmt.Errorf("demo não recebe argumentos: %s", strings.Join(resto, " "))
		}
		return imprimir(RelatorioDemo(), jsonSaida)
	case "scan":
		jsonSaida, resto, err := extrairJSON(args[1:])
		if err != nil {
			return err
		}
		if len(resto) != 1 {
			return fmt.Errorf("uso: scan <pasta> [--json]")
		}
		rel, err := Observar(resto[0])
		if err != nil {
			return err
		}
		return imprimir(rel, jsonSaida)
	case "serve":
		porta := 4500
		resto := args[1:]
		for len(resto) > 0 {
			if resto[0] == "--port" && len(resto) >= 2 {
				var p int
				if _, err := fmt.Sscan(resto[1], &p); err != nil || p < 1 || p > 65535 {
					return fmt.Errorf("porta inválida: %s", resto[1])
				}
				porta = p
				resto = resto[2:]
			} else {
				return fmt.Errorf("argumento desconhecido para serve: %s", resto[0])
			}
		}
		return Servir(porta)
	case "grafico":
		destino := filepath.Join("assets", "grafico.svg")
		if len(args) == 2 {
			destino = args[1]
		} else if len(args) > 2 {
			return fmt.Errorf("uso: grafico [arquivo]")
		}
		if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil && filepath.Dir(destino) != "." {
			return err
		}
		if err := os.WriteFile(destino, []byte(GraficoSVG(RelatorioDemo())), 0o644); err != nil {
			return err
		}
		fmt.Println("gráfico escrito em", destino)
		return nil
	default:
		return fmt.Errorf("comando desconhecido: %s (tente: help)", args[0])
	}
}

func extrairJSON(args []string) (bool, []string, error) {
	jsonSaida := false
	var resto []string
	for _, a := range args {
		switch a {
		case "--json":
			jsonSaida = true
		default:
			if strings.HasPrefix(a, "--") {
				return false, nil, fmt.Errorf("opção desconhecida: %s", a)
			}
			resto = append(resto, a)
		}
	}
	return jsonSaida, resto, nil
}

func imprimir(rel Relatorio, jsonSaida bool) error {
	if jsonSaida {
		dados, err := json.MarshalIndent(rel, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(dados))
		return nil
	}
	fmt.Printf("🔭 ARA 450 Cúpula — observação de %s\n", rel.Projeto)
	fmt.Printf("   fonte: %s\n\n", rel.Observado)
	for _, s := range rel.Sinais {
		fmt.Printf("  %-22s ★ %-8s %5s/100  (peso %s → +%s)\n",
			s.Nome, s.Estrela, fmtNota(s.Nota), fmtNota(s.Peso), fmtNota(s.Contribuicao))
		for _, v := range s.Verificacoes {
			marca := "·"
			if v.OK {
				marca = "✦"
			}
			fmt.Printf("      %s %-38s %s/%s — %s\n",
				marca, v.Nome, fmtNota(v.Pontos), fmtNota(v.Maximo), v.Evidencia)
		}
	}
	fmt.Printf("\n  NOTA %s/100 — %s\n  %s\n", fmtNota(rel.Nota), rel.Conceito, rel.Veredito)
	return nil
}
