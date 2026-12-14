// ARA 450 Cúpula — saúde do repositório a partir de sinais locais.
//
// O núcleo é uma função pura: fatos observados no disco entram,
// uma nota ponderada explicável sai. Cada sinal vale um peso fixo
// (somando 100) e cada ponto é rastreável até uma verificação
// nomeada, com a evidência que a sustentou. Nada aqui conhece
// rede: não há consulta ao GitHub nem a qualquer serviço.
package main

import (
	"fmt"
	"math"
	"strings"
)

// Verificacao é um item pontuável dentro de um sinal.
type Verificacao struct {
	Nome      string  `json:"nome"`
	Pontos    float64 `json:"pontos"` // pontos ganhos (0..Maximo)
	Maximo    float64 `json:"maximo"` // teto do item dentro do sinal (escala 0..100)
	OK        bool    `json:"ok"`
	Evidencia string  `json:"evidencia"`
}

// Sinal é uma das seis constelações observadas.
type Sinal struct {
	ID           string        `json:"id"`
	Nome         string        `json:"nome"`
	Estrela      string        `json:"estrela"` // nome da estrela na carta celeste
	Peso         float64       `json:"peso"`    // peso na nota final (soma 100)
	Nota         float64       `json:"nota"`    // 0..100 dentro do sinal
	Contribuicao float64       `json:"contribuicao"`
	Resumo       string        `json:"resumo"`
	Verificacoes []Verificacao `json:"verificacoes"`
}

// Relatorio é a observação completa de um repositório.
type Relatorio struct {
	Projeto   string  `json:"projeto"`
	Origem    string  `json:"origem"` // "demo" ou caminho local observado
	Nota      float64 `json:"nota"`   // 0..100, uma casa decimal
	Conceito  string  `json:"conceito"`
	Veredito  string  `json:"veredito"`
	Sinais    []Sinal `json:"sinais"`
	Observado string  `json:"observado"` // descrição da fonte dos fatos
}

// Fatos são os sinais brutos lidos do disco (ou da demo embutida).
// Separar fatos de pontuação deixa a nota auditável e testável.
type Fatos struct {
	Projeto string

	// README
	ReadmeExiste  bool
	ReadmeBytes   int
	ReadmeTitulo  bool // tem título de nível 1
	ReadmeUso     bool // seção de uso/instalação/como rodar
	ReadmeImagem  bool // imagem, logo ou badge
	ReadmeArquivo string

	// Testes
	ArquivosTeste int
	ExemplosTeste []string

	// CI
	CIExiste   bool
	CIArquivos []string
	CIGatilho  bool // push ou pull_request
	CITeste    bool // passo de teste/build/vet

	// Licença
	LicencaExiste    bool
	LicencaArquivo   string
	LicencaTipo      string // "MIT", "Apache-2.0", "GPL", "" se não reconhecida
	LicencaCopyright bool

	// Changelog
	ChangelogExiste   bool
	ChangelogArquivo  string
	ChangelogVersao   bool // menciona versão ou data
	ChangelogEntradas int  // cabeçalhos de entrada (## ...)

	// Git local
	GitRepo       bool
	GitCommits    int
	GitUltimoDias int  // dias desde o último commit; -1 = desconhecido
	GitLimpo      bool // árvore de trabalho sem alterações
	GitDetalhe    string
}

func verificacao(nome string, maximo float64, ok bool, evidencia string) Verificacao {
	pontos := 0.0
	if ok {
		pontos = maximo
	}
	return Verificacao{Nome: nome, Pontos: pontos, Maximo: maximo, OK: ok, Evidencia: evidencia}
}

func montarSinal(id, nome, estrela string, peso float64, resumo string, vs []Verificacao) Sinal {
	nota := 0.0
	for _, v := range vs {
		nota += v.Pontos
	}
	return Sinal{
		ID: id, Nome: nome, Estrela: estrela, Peso: peso,
		Nota: arredondar1(nota), Contribuicao: arredondar1(nota * peso / 100),
		Resumo: resumo, Verificacoes: vs,
	}
}

func arredondar1(x float64) float64 { return math.Round(x*10) / 10 }

// Conceito traduz a nota numa faixa nomeada.
func Conceito(nota float64) string {
	switch {
	case nota >= 90:
		return "Excelente"
	case nota >= 75:
		return "Saudável"
	case nota >= 50:
		return "Atenção"
	case nota >= 25:
		return "Frágil"
	default:
		return "Crítico"
	}
}

// Avaliar transforma fatos em relatório pontuado. Pesos:
// README 20 · Testes 20 · CI 15 · Licença 15 · Changelog 10 · Git 20.
func Avaliar(f Fatos, origem, observado string) Relatorio {
	sinais := []Sinal{
		sinalReadme(f), sinalTestes(f), sinalCI(f),
		sinalLicenca(f), sinalChangelog(f), sinalGit(f),
	}
	nota := 0.0
	for _, s := range sinais {
		nota += s.Contribuicao
	}
	nota = arredondar1(nota)
	return Relatorio{
		Projeto: f.Projeto, Origem: origem, Nota: nota,
		Conceito: Conceito(nota), Veredito: veredito(sinais, nota),
		Sinais: sinais, Observado: observado,
	}
}

func sinalReadme(f Fatos) Sinal {
	evExiste := "nenhum README encontrado na raiz"
	if f.ReadmeExiste {
		evExiste = fmt.Sprintf("%s presente (%d bytes)", nomeOu(f.ReadmeArquivo, "README"), f.ReadmeBytes)
	}
	evTamanho := fmt.Sprintf("%d bytes (meta: 500)", f.ReadmeBytes)
	vs := []Verificacao{
		verificacao("README presente", 40, f.ReadmeExiste, evExiste),
		verificacao("Título de nível 1", 15, f.ReadmeExiste && f.ReadmeTitulo, simNao(f.ReadmeTitulo, "título “# …” ou <h1> encontrado", "sem título “# …” nem <h1>")),
		verificacao("Conteúdo substancial (≥ 500 bytes)", 15, f.ReadmeBytes >= 500, evTamanho),
		verificacao("Seção de uso ou instalação", 15, f.ReadmeUso, simNao(f.ReadmeUso, "seção de uso/instalação detectada", "nenhuma seção de uso/instalação")),
		verificacao("Imagem, logo ou badge", 15, f.ReadmeImagem, simNao(f.ReadmeImagem, "imagem/badge no README", "sem imagem nem badge")),
	}
	resumo := "sem README — a cúpula não vê a fachada do projeto"
	if f.ReadmeExiste {
		resumo = fmt.Sprintf("%s, %d bytes", nomeOu(f.ReadmeArquivo, "README"), f.ReadmeBytes)
	}
	return montarSinal("readme", "README", "Vega", 20, resumo, vs)
}

func sinalTestes(f Fatos) Sinal {
	ex := "nenhum arquivo de teste encontrado"
	if len(f.ExemplosTeste) > 0 {
		ex = strings.Join(f.ExemplosTeste, ", ")
	}
	vs := []Verificacao{
		verificacao("Há arquivos de teste", 50, f.ArquivosTeste >= 1,
			fmt.Sprintf("%d arquivo(s) de teste — %s", f.ArquivosTeste, ex)),
		verificacao("Cobertura mínima (≥ 3 arquivos)", 25, f.ArquivosTeste >= 3,
			fmt.Sprintf("%d arquivo(s) (meta: 3)", f.ArquivosTeste)),
		verificacao("Suíte ampla (≥ 5 arquivos)", 25, f.ArquivosTeste >= 5,
			fmt.Sprintf("%d arquivo(s) (meta: 5)", f.ArquivosTeste)),
	}
	resumo := fmt.Sprintf("%d arquivo(s) de teste no disco", f.ArquivosTeste)
	return montarSinal("testes", "Testes", "Altair", 20, resumo, vs)
}

func sinalCI(f Fatos) Sinal {
	ev := "nenhum workflow em .github/workflows"
	if f.CIExiste {
		ev = strings.Join(f.CIArquivos, ", ")
	}
	vs := []Verificacao{
		verificacao("Workflow de CI presente", 60, f.CIExiste, ev),
		verificacao("Gatilho em push/pull request", 20, f.CIGatilho,
			simNao(f.CIGatilho, "push/pull_request declarado", "gatilho não detectado")),
		verificacao("Passo de teste ou build", 20, f.CITeste,
			simNao(f.CITeste, "comando de teste/build no workflow", "nenhum passo de teste/build detectado")),
	}
	resumo := "sem CI local detectável"
	if f.CIExiste {
		resumo = fmt.Sprintf("%d workflow(s) em .github/workflows", len(f.CIArquivos))
	}
	return montarSinal("ci", "Integração contínua", "Deneb", 15, resumo, vs)
}

func sinalLicenca(f Fatos) Sinal {
	evTipo := "tipo de licença não reconhecido no texto"
	if f.LicencaTipo != "" {
		evTipo = "texto reconhecido como " + f.LicencaTipo
	}
	evExiste := "nenhum arquivo de licença na raiz"
	if f.LicencaExiste {
		evExiste = nomeOu(f.LicencaArquivo, "LICENSE") + " presente"
	}
	vs := []Verificacao{
		verificacao("Arquivo de licença presente", 60, f.LicencaExiste, evExiste),
		verificacao("Licença reconhecida (MIT/Apache/GPL…)", 25, f.LicencaTipo != "", evTipo),
		verificacao("Linha de copyright com ano", 15, f.LicencaCopyright,
			simNao(f.LicencaCopyright, "copyright com ano encontrado", "sem linha de copyright com ano")),
	}
	resumo := "sem licença declarada"
	if f.LicencaExiste && f.LicencaTipo != "" {
		resumo = "licença " + f.LicencaTipo + " declarada"
	} else if f.LicencaExiste {
		resumo = "licença presente, tipo não reconhecido"
	}
	return montarSinal("licenca", "Licença", "Polaris", 15, resumo, vs)
}

func sinalChangelog(f Fatos) Sinal {
	evExiste := "nenhum CHANGELOG encontrado"
	if f.ChangelogExiste {
		evExiste = nomeOu(f.ChangelogArquivo, "CHANGELOG.md") + " presente"
	}
	vs := []Verificacao{
		verificacao("Changelog presente", 60, f.ChangelogExiste, evExiste),
		verificacao("Versão ou data registrada", 25, f.ChangelogVersao,
			simNao(f.ChangelogVersao, "versão/data encontrada no texto", "sem versão nem data detectável")),
		verificacao("Histórico com ≥ 3 entradas", 15, f.ChangelogEntradas >= 3,
			fmt.Sprintf("%d entrada(s) “## …” (meta: 3)", f.ChangelogEntradas)),
	}
	resumo := "sem changelog"
	if f.ChangelogExiste {
		resumo = fmt.Sprintf("%d entrada(s) registrada(s)", f.ChangelogEntradas)
	}
	return montarSinal("changelog", "Changelog", "Antares", 10, resumo, vs)
}

func sinalGit(f Fatos) Sinal {
	evUltimo := "data do último commit desconhecida"
	recente := f.GitRepo && f.GitUltimoDias >= 0 && f.GitUltimoDias <= 90
	if f.GitUltimoDias >= 0 {
		evUltimo = fmt.Sprintf("último commit há %d dia(s) (janela: 90)", f.GitUltimoDias)
	}
	evRepo := "não é um repositório Git local"
	if f.GitRepo {
		evRepo = "repositório Git local detectado"
		if f.GitDetalhe != "" {
			evRepo += " — " + f.GitDetalhe
		}
	}
	vs := []Verificacao{
		verificacao("Repositório Git local", 25, f.GitRepo, evRepo),
		verificacao("Histórico com ≥ 10 commits", 25, f.GitCommits >= 10,
			fmt.Sprintf("%d commit(s) no histórico local (meta: 10)", f.GitCommits)),
		verificacao("Atividade recente (≤ 90 dias)", 30, recente, evUltimo),
		verificacao("Árvore de trabalho limpa", 20, f.GitRepo && f.GitLimpo,
			simNao(f.GitRepo && f.GitLimpo, "sem alterações pendentes", "alterações pendentes ou sem repositório")),
	}
	resumo := "sem atividade Git local"
	if f.GitRepo {
		resumo = fmt.Sprintf("%d commit(s), último há %d dia(s)", f.GitCommits, max(f.GitUltimoDias, 0))
	}
	return montarSinal("git", "Atividade Git local", "Sirius", 20, resumo, vs)
}

func veredito(sinais []Sinal, nota float64) string {
	// O sinal mais fraco (menor nota; desempate pela ordem da carta)
	// nomeia o próximo cuidado — é a estrela mais apagada da noite.
	fraco := sinais[0]
	for _, s := range sinais[1:] {
		if s.Nota < fraco.Nota {
			fraco = s
		}
	}
	switch Conceito(nota) {
	case "Excelente":
		return fmt.Sprintf("Céu limpo: todos os sinais brilham; o mais discreto é %s (%s/100).", fraco.Nome, fmtNota(fraco.Nota))
	case "Saudável":
		return fmt.Sprintf("Boa noite de observação — cuide primeiro de %s (%s/100), a estrela mais apagada.", fraco.Nome, fmtNota(fraco.Nota))
	case "Atenção":
		return fmt.Sprintf("Nuvens no horizonte: %s (%s/100) pede atenção antes da próxima observação.", fraco.Nome, fmtNota(fraco.Nota))
	case "Frágil":
		return fmt.Sprintf("Poucas estrelas visíveis: comece por %s (%s/100) e reobserve.", fraco.Nome, fmtNota(fraco.Nota))
	default:
		return fmt.Sprintf("Cúpula fechada pela neblina: %s (%s/100) é o primeiro sinal a recuperar.", fraco.Nome, fmtNota(fraco.Nota))
	}
}

// fmtNota formata com vírgula decimal pt-BR, sem casa quando inteiro.
func fmtNota(x float64) string {
	s := fmt.Sprintf("%.1f", x)
	s = strings.Replace(s, ".", ",", 1)
	return strings.TrimSuffix(s, ",0")
}

func simNao(ok bool, sim, nao string) string {
	if ok {
		return sim
	}
	return nao
}

func nomeOu(s, padrao string) string {
	if strings.TrimSpace(s) == "" {
		return padrao
	}
	return s
}
