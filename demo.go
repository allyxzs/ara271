package main

// Dados fictícios fixos da demo — nenhuma comunidade real.
func entradaDemo() Entrada {
	return Entrada{
		Comunidade: "Coletivo Ponte (fictício)",
		Dimensoes: []DimensaoEntrada{
			{Nome: "Acolhimento", Nota: 4.2, Respostas: 48},
			{Nome: "Voz e participação", Nota: 3.1, Respostas: 45},
			{Nome: "Acessibilidade", Nota: 2.6, Respostas: 39},
			{Nome: "Representatividade", Nota: 3.8, Respostas: 44},
			{Nome: "Segurança psicológica", Nota: 4.0, Respostas: 46},
			{Nome: "Pertencimento", Nota: 4.4, Respostas: 50},
		},
		Praticas: []PraticaEntrada{
			{Nome: "Código de conduta publicado", Categoria: "convivência", Adotada: true},
			{Nome: "Canal de escuta sigiloso", Categoria: "convivência", Adotada: true},
			{Nome: "Legendas nos encontros online", Categoria: "acessibilidade", Adotada: true},
			{Nome: "Intérprete de Libras nos eventos grandes", Categoria: "acessibilidade", Adotada: false},
			{Nome: "Rodízio de facilitação", Categoria: "participação", Adotada: true},
			{Nome: "Pauta aberta com registro de falas", Categoria: "participação", Adotada: false},
			{Nome: "Boas-vindas com pessoa de referência", Categoria: "acolhimento", Adotada: true},
			{Nome: "Horários variados para quem trabalha e cuida", Categoria: "acolhimento", Adotada: false},
		},
	}
}

func demo() Relatorio {
	r, err := analisar(entradaDemo())
	if err != nil {
		panic(err)
	}
	return r
}
