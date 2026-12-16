package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const uso = `ARA 271 · Diversidade & Pertencimento — comunidades inclusivas e acolhedoras

Uso:
  ara271 demo                      relatório da demo offline (dados fictícios)
  ara271 analisar <pulso.json>     analisa dimensões e práticas (JSON local)
  ara271 grafico [saida.svg]       gera o gráfico SVG do pulso
  ara271 serve                     página local em http://127.0.0.1:2710
  ara271 --version                 versão
`

func main() {
	args := os.Args[1:]
	comando := ""
	if len(args) > 0 {
		comando = args[0]
	}
	switch comando {
	case "", "-h", "--help", "ajuda":
		fmt.Print(uso)
	case "--version":
		fmt.Printf("ara271 %s\n", versao)
	case "demo":
		fmt.Print(textoRelatorio(demo()))
	case "analisar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara271 analisar <pulso.json>")
			os.Exit(2)
		}
		dados, err := os.ReadFile(args[1])
		if err == nil {
			var e Entrada
			if err = json.Unmarshal(dados, &e); err == nil {
				var r Relatorio
				if r, err = analisar(e); err == nil {
					fmt.Print(textoRelatorio(r))
					return
				}
			}
		}
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG(demo())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Printf("gráfico escrito em %s\n", destino)
	case "serve":
		if err := servir(); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", comando, uso)
		os.Exit(2)
	}
}
