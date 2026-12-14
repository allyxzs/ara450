// Demo embutida e determinística: um repositório-exemplo fictício
// ("observatorio-exemplo") descrito por fatos fixos que passam pela
// mesma função de pontuação do scan real. Os mesmos números em
// qualquer máquina, em qualquer data — são os valores-âncora.
package main

// FatosDemo devolve os fatos fixos do repositório-exemplo.
//
// Âncoras: README 100 · Testes 75 (4 arquivos) · CI 100 ·
// Licença 100 (MIT) · Changelog 85 (2 entradas) · Git 80
// (42 commits, último há 12 dias, árvore com alterações).
// Nota ponderada: 20 + 15 + 15 + 15 + 8,5 + 16 = 89,5 (Saudável).
func FatosDemo() Fatos {
	return Fatos{
		Projeto: "observatorio-exemplo",

		ReadmeExiste: true, ReadmeArquivo: "README.md", ReadmeBytes: 4200,
		ReadmeTitulo: true, ReadmeUso: true, ReadmeImagem: true,

		ArquivosTeste: 4,
		ExemplosTeste: []string{"cupula_test.go", "scan_test.go", "web_test.go"},

		CIExiste:   true,
		CIArquivos: []string{"ci.yml"},
		CIGatilho:  true, CITeste: true,

		LicencaExiste: true, LicencaArquivo: "LICENSE",
		LicencaTipo: "MIT", LicencaCopyright: true,

		ChangelogExiste: true, ChangelogArquivo: "CHANGELOG.md",
		ChangelogVersao: true, ChangelogEntradas: 2,

		GitRepo: true, GitCommits: 42, GitUltimoDias: 12, GitLimpo: false,
		GitDetalhe: "histórico local do exemplo",
	}
}

// RelatorioDemo é a observação do exemplo embutido.
func RelatorioDemo() Relatorio {
	return Avaliar(FatosDemo(), "demo embutida",
		"repositório-exemplo determinístico embutido no programa (sem ler o disco)")
}
