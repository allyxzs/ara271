package main

// Núcleo do ARA 271 — Diversidade & Pertencimento.
// Pulso de pertencimento por dimensão, práticas inclusivas adotadas e
// recomendações determinísticas — 100% local, só biblioteca padrão.

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
)

const (
	versao         = "1.0.0"
	porta          = 2710
	dataReferencia = "2026-12-16"
)

var reSegredo = regexp.MustCompile(`(?i)(token|senha|password|secret|api[_-]?key|bearer)\s*[:=]\s*\S+`)

// mascarar esconde segredos colados por engano em campos livres.
func mascarar(s string) string {
	return reSegredo.ReplaceAllString(s, "$1 ••••")
}

type DimensaoEntrada struct {
	Nome      string  `json:"nome"`
	Nota      float64 `json:"nota"` // 0 a 5
	Respostas int     `json:"respostas"`
}

type PraticaEntrada struct {
	Nome      string `json:"nome"`
	Categoria string `json:"categoria"`
	Adotada   bool   `json:"adotada"`
}

type Entrada struct {
	Comunidade string            `json:"comunidade"`
	Dimensoes  []DimensaoEntrada `json:"dimensoes"`
	Praticas   []PraticaEntrada  `json:"praticas"`
}

type Dimensao struct {
	Nome      string  `json:"nome"`
	Nota      float64 `json:"nota"`
	Respostas int     `json:"respostas"`
	PulsoPct  float64 `json:"pulso_pct"`
	Leitura   string  `json:"leitura"`
}

type CategoriaPraticas struct {
	Categoria string `json:"categoria"`
	Adotadas  int    `json:"adotadas"`
	Total     int    `json:"total"`
}

type Relatorio struct {
	Agente          string              `json:"agente"`
	DataReferencia  string              `json:"data_referencia"`
	Comunidade      string              `json:"comunidade"`
	IndicePulso     float64             `json:"indice_pulso"`
	TotalRespostas  int                 `json:"total_respostas"`
	Dimensoes       []Dimensao          `json:"dimensoes"`
	MaisForte       string              `json:"dimensao_mais_forte"`
	MaisFraca       string              `json:"dimensao_mais_fraca"`
	Praticas        []PraticaEntrada    `json:"praticas"`
	PraticasPct     float64             `json:"praticas_pct"`
	PorCategoria    []CategoriaPraticas `json:"praticas_por_categoria"`
	Recomendacoes   []string            `json:"recomendacoes"`
	Alertas         []string            `json:"alertas"`
}

func leitura(nota float64) string {
	switch {
	case nota >= 4.5:
		return "forte"
	case nota >= 3.8:
		return "saudável"
	case nota >= 3.0:
		return "em construção"
	default:
		return "precisa de cuidado"
	}
}

// recomendacaoPorDimensao: mapa determinístico de primeiros passos.
func recomendacaoPorDimensao(nome string) string {
	chave := strings.ToLower(nome)
	switch {
	case strings.Contains(chave, "acess"):
		return "auditar acessibilidade dos encontros (legenda, Libras, espaço físico, materiais em formatos acessíveis) e publicar o plano"
	case strings.Contains(chave, "voz"), strings.Contains(chave, "participa"):
		return "criar rodízio de facilitação e pauta aberta, com registro de quem falou e de quem ainda não falou"
	case strings.Contains(chave, "representa"):
		return "revisar quem aparece nas comunicações e nas decisões, com metas públicas de representatividade"
	case strings.Contains(chave, "seguran"):
		return "combinar e publicar um código de conduta com canal de escuta sigiloso e resposta em prazo definido"
	case strings.Contains(chave, "acolh"):
		return "criar ritual de boas-vindas com pessoa de referência para quem chega e check-in nas primeiras semanas"
	case strings.Contains(chave, "pertenc"):
		return "celebrar contribuições publicamente e criar espaços de convivência fora das pautas formais"
	default:
		return "ouvir quem vive essa dimensão em roda de conversa e definir um primeiro passo com responsável e prazo"
	}
}

func arredondar(n float64) float64 { return math.Round(n*10) / 10 }

func analisar(e Entrada) (Relatorio, error) {
	comunidade := mascarar(strings.TrimSpace(e.Comunidade))
	if comunidade == "" {
		comunidade = "comunidade sem nome"
	}
	if len(e.Dimensoes) == 0 {
		return Relatorio{}, fmt.Errorf("entrada precisa de 'dimensoes': lista não vazia")
	}
	dimensoes := make([]Dimensao, 0, len(e.Dimensoes))
	totalRespostas := 0
	somaPonderada := 0.0
	for _, d := range e.Dimensoes {
		nome := mascarar(strings.TrimSpace(d.Nome))
		if nome == "" {
			return Relatorio{}, fmt.Errorf("dimensão sem nome")
		}
		if d.Nota < 0 || d.Nota > 5 {
			return Relatorio{}, fmt.Errorf("nota de %q fora da escala 0–5", nome)
		}
		if d.Respostas < 0 {
			return Relatorio{}, fmt.Errorf("respostas de %q não pode ser negativo", nome)
		}
		peso := d.Respostas
		if peso == 0 {
			peso = 1
		}
		somaPonderada += d.Nota * float64(peso)
		totalRespostas += d.Respostas
		dimensoes = append(dimensoes, Dimensao{
			Nome: nome, Nota: arredondar(d.Nota), Respostas: d.Respostas,
			PulsoPct: arredondar(100 * d.Nota / 5), Leitura: leitura(d.Nota),
		})
	}
	pesoTotal := 0.0
	for _, d := range e.Dimensoes {
		if d.Respostas == 0 {
			pesoTotal++
		} else {
			pesoTotal += float64(d.Respostas)
		}
	}
	indice := arredondar(100 * (somaPonderada / pesoTotal) / 5)

	ordenadas := append([]Dimensao(nil), dimensoes...)
	sort.Slice(ordenadas, func(i, j int) bool {
		if ordenadas[i].Nota != ordenadas[j].Nota {
			return ordenadas[i].Nota > ordenadas[j].Nota
		}
		return ordenadas[i].Nome < ordenadas[j].Nome
	})

	praticas := make([]PraticaEntrada, 0, len(e.Praticas))
	categorias := map[string]*CategoriaPraticas{}
	adotadas := 0
	for _, p := range e.Praticas {
		nome := mascarar(strings.TrimSpace(p.Nome))
		if nome == "" {
			return Relatorio{}, fmt.Errorf("prática sem nome")
		}
		categoria := mascarar(strings.TrimSpace(p.Categoria))
		if categoria == "" {
			categoria = "geral"
		}
		praticas = append(praticas, PraticaEntrada{Nome: nome, Categoria: categoria, Adotada: p.Adotada})
		c, ok := categorias[categoria]
		if !ok {
			c = &CategoriaPraticas{Categoria: categoria}
			categorias[categoria] = c
		}
		c.Total++
		if p.Adotada {
			c.Adotadas++
			adotadas++
		}
	}
	porCategoria := make([]CategoriaPraticas, 0, len(categorias))
	for _, c := range categorias {
		porCategoria = append(porCategoria, *c)
	}
	sort.Slice(porCategoria, func(i, j int) bool {
		return porCategoria[i].Categoria < porCategoria[j].Categoria
	})
	praticasPct := 0.0
	if len(praticas) > 0 {
		praticasPct = arredondar(100 * float64(adotadas) / float64(len(praticas)))
	}

	var recomendacoes, alertas []string
	// As duas dimensões mais fracas geram recomendação; nota < 3 vira alerta.
	for i := len(ordenadas) - 1; i >= 0 && len(recomendacoes) < 2; i-- {
		d := ordenadas[i]
		recomendacoes = append(recomendacoes,
			fmt.Sprintf("%s (%.1f/5): %s", d.Nome, d.Nota, recomendacaoPorDimensao(d.Nome)))
	}
	for _, d := range dimensoes {
		if d.Nota < 3 {
			alertas = append(alertas, fmt.Sprintf(
				"%s em %.1f/5 — %s; tratar como prioridade, não como média", d.Nome, d.Nota, d.Leitura))
		}
	}
	for _, p := range praticas {
		if !p.Adotada {
			recomendacoes = append(recomendacoes,
				fmt.Sprintf("prática ainda não adotada (%s): %s", p.Categoria, p.Nome))
		}
	}
	if recomendacoes == nil {
		recomendacoes = []string{}
	}
	if alertas == nil {
		alertas = []string{}
	}

	return Relatorio{
		Agente: "ara271", DataReferencia: dataReferencia, Comunidade: comunidade,
		IndicePulso: indice, TotalRespostas: totalRespostas, Dimensoes: dimensoes,
		MaisForte: ordenadas[0].Nome, MaisFraca: ordenadas[len(ordenadas)-1].Nome,
		Praticas: praticas, PraticasPct: praticasPct, PorCategoria: porCategoria,
		Recomendacoes: recomendacoes, Alertas: alertas,
	}, nil
}

func textoRelatorio(r Relatorio) string {
	var b strings.Builder
	b.WriteString("ARA 271 · Diversidade & Pertencimento — comunidades inclusivas e acolhedoras\n")
	fmt.Fprintf(&b, "Comunidade: %s · referência: %s (demo offline, dados fictícios)\n",
		r.Comunidade, r.DataReferencia)
	fmt.Fprintf(&b, "Pulso de pertencimento: %.1f/100 · %d respostas · práticas inclusivas adotadas: %.1f%%\n",
		r.IndicePulso, r.TotalRespostas, r.PraticasPct)
	fmt.Fprintf(&b, "Dimensão mais forte: %s · mais fraca: %s\n\nDimensões:\n", r.MaisForte, r.MaisFraca)
	for _, d := range r.Dimensoes {
		fmt.Fprintf(&b, "  %.1f/5  %-26s %3d respostas · %s\n", d.Nota, d.Nome, d.Respostas, d.Leitura)
	}
	b.WriteString("\nPráticas inclusivas:\n")
	for _, p := range r.Praticas {
		marca := " "
		if p.Adotada {
			marca = "x"
		}
		fmt.Fprintf(&b, "  [%s] (%s) %s\n", marca, p.Categoria, p.Nome)
	}
	if len(r.Alertas) > 0 {
		b.WriteString("\nAlertas:\n")
		for _, a := range r.Alertas {
			fmt.Fprintf(&b, "  ! %s\n", a)
		}
	}
	b.WriteString("\nRecomendações (primeiros passos):\n")
	for _, rec := range r.Recomendacoes {
		fmt.Fprintf(&b, "  → %s\n", rec)
	}
	b.WriteString("\nNota: o pulso resume percepções de quem respondeu; ele não substitui escuta " +
		"qualitativa nem mede quem já saiu da comunidade. Leia as dimensões, não só a média.\n")
	return b.String()
}
