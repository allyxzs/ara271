package main

import (
	"strings"
	"testing"
)

func TestDemoTotais(t *testing.T) {
	r := demo()
	if r.TotalRespostas != 272 {
		t.Fatalf("respostas = %d, esperado 272", r.TotalRespostas)
	}
	if r.MaisForte != "Pertencimento" || r.MaisFraca != "Acessibilidade" {
		t.Fatalf("forte=%q fraca=%q", r.MaisForte, r.MaisFraca)
	}
	if r.PraticasPct != 62.5 {
		t.Fatalf("práticas = %.1f, esperado 62.5", r.PraticasPct)
	}
	if r.IndicePulso <= 0 || r.IndicePulso >= 100 {
		t.Fatalf("índice fora do intervalo: %.1f", r.IndicePulso)
	}
}

func TestDemoDeterministica(t *testing.T) {
	if textoRelatorio(demo()) != textoRelatorio(demo()) {
		t.Fatal("relatório da demo não é determinístico")
	}
	if graficoSVG(demo()) != graficoSVG(demo()) {
		t.Fatal("gráfico não é determinístico")
	}
}

func TestAlertaDimensaoFraca(t *testing.T) {
	r := demo()
	achou := false
	for _, a := range r.Alertas {
		if strings.Contains(a, "Acessibilidade") {
			achou = true
		}
	}
	if !achou {
		t.Fatalf("alerta de acessibilidade ausente: %v", r.Alertas)
	}
}

func TestRecomendacoesDasMaisFracasEPraticas(t *testing.T) {
	r := demo()
	texto := strings.Join(r.Recomendacoes, "\n")
	for _, trecho := range []string{"Acessibilidade", "Libras", "Voz e participação", "Pauta aberta"} {
		if !strings.Contains(texto, trecho) {
			t.Fatalf("recomendação sem %q:\n%s", trecho, texto)
		}
	}
}

func TestLeituras(t *testing.T) {
	casos := map[float64]string{4.8: "forte", 4.0: "saudável", 3.2: "em construção", 2.0: "precisa de cuidado"}
	for nota, esperado := range casos {
		if leitura(nota) != esperado {
			t.Fatalf("leitura(%.1f) = %q, esperado %q", nota, leitura(nota), esperado)
		}
	}
}

func TestEntradaInvalida(t *testing.T) {
	if _, err := analisar(Entrada{}); err == nil {
		t.Fatal("sem dimensões deveria falhar")
	}
	if _, err := analisar(Entrada{Dimensoes: []DimensaoEntrada{{Nome: "X", Nota: 6}}}); err == nil {
		t.Fatal("nota acima de 5 deveria falhar")
	}
	if _, err := analisar(Entrada{Dimensoes: []DimensaoEntrada{{Nota: 3}}}); err == nil {
		t.Fatal("dimensão sem nome deveria falhar")
	}
	if _, err := analisar(Entrada{
		Dimensoes: []DimensaoEntrada{{Nome: "X", Nota: 3}},
		Praticas:  []PraticaEntrada{{Categoria: "geral"}},
	}); err == nil {
		t.Fatal("prática sem nome deveria falhar")
	}
}

func TestSegredoMascarado(t *testing.T) {
	r, err := analisar(Entrada{
		Comunidade: "Coletivo token=abc123secreto",
		Dimensoes:  []DimensaoEntrada{{Nome: "Acolhimento", Nota: 4, Respostas: 10}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(textoRelatorio(r), "abc123secreto") {
		t.Fatal("segredo vazou no relatório")
	}
	if !strings.Contains(r.Comunidade, "••••") {
		t.Fatalf("comunidade sem máscara: %q", r.Comunidade)
	}
}

func TestGraficoConteudo(t *testing.T) {
	svg := graficoSVG(demo())
	if !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, "Acessibilidade") {
		t.Fatal("gráfico incompleto")
	}
}

func TestCategoriasDePraticas(t *testing.T) {
	r := demo()
	for _, c := range r.PorCategoria {
		if c.Categoria == "acessibilidade" && (c.Adotadas != 1 || c.Total != 2) {
			t.Fatalf("acessibilidade = %+v", c)
		}
	}
}
