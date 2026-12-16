# ARA 271 · Diversidade & Pertencimento

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo do ARA 271">

> **Comunidades inclusivas e acolhedoras — o pulso do pertencimento, sem sair da sua máquina.**

O Diversidade & Pertencimento transforma uma escuta da comunidade em painel
acionável: o **pulso de pertencimento** por dimensão (acolhimento, voz,
acessibilidade, representatividade, segurança psicológica…), as **práticas
inclusivas** já adotadas e as que faltam, alertas para dimensão em sofrimento
e **recomendações** de primeiros passos. Tudo **local e privado**, só em
`127.0.0.1:2710` — percepção de comunidade é dado sensível e não precisa de nuvem.

## O que ele faz

- **Índice do pulso** (0–100): média das dimensões ponderada pelo número de
  respostas — dimensão com mais escuta pesa mais, sem esconder as fracas.
- **Leitura por dimensão** (forte, saudável, em construção, precisa de
  cuidado) e destaque da mais forte e da mais fraca.
- **Alerta** para qualquer dimensão abaixo de 3/5: prioridade, não média.
- **Práticas inclusivas** por categoria (convivência, acessibilidade,
  participação, acolhimento), com percentual adotado.
- **Recomendações determinísticas**: primeiro passo para as duas dimensões
  mais fracas + cada prática ainda não adotada.
- Segredos colados por engano em campos livres são **mascarados** na saída.

> **Nota honesta:** o pulso resume percepções de **quem respondeu**. Ele não
> substitui escuta qualitativa e não mede quem já saiu da comunidade — muitas
> vezes, justamente quem menos pertencia. Leia as dimensões, não só a média.

## Demo (saída real, dados fictícios)

```text
ARA 271 · Diversidade & Pertencimento — comunidades inclusivas e acolhedoras
Comunidade: Coletivo Ponte (fictício) · referência: 2026-12-16 (demo offline, dados fictícios)
Pulso de pertencimento: 74.5/100 · 272 respostas · práticas inclusivas adotadas: 62.5%
Dimensão mais forte: Pertencimento · mais fraca: Acessibilidade

Dimensões:
  4.2/5  Acolhimento                 48 respostas · saudável
  3.1/5  Voz e participação          45 respostas · em construção
  2.6/5  Acessibilidade              39 respostas · precisa de cuidado
  3.8/5  Representatividade          44 respostas · saudável
  4.0/5  Segurança psicológica       46 respostas · saudável
  4.4/5  Pertencimento               50 respostas · saudável

Práticas inclusivas:
  [x] (convivência) Código de conduta publicado
  [x] (convivência) Canal de escuta sigiloso
  [x] (acessibilidade) Legendas nos encontros online
  [ ] (acessibilidade) Intérprete de Libras nos eventos grandes
  [x] (participação) Rodízio de facilitação
  [ ] (participação) Pauta aberta com registro de falas
  [x] (acolhimento) Boas-vindas com pessoa de referência
  [ ] (acolhimento) Horários variados para quem trabalha e cuida

Alertas:
  ! Acessibilidade em 2.6/5 — precisa de cuidado; tratar como prioridade, não como média

Recomendações (primeiros passos):
  → Acessibilidade (2.6/5): auditar acessibilidade dos encontros (legenda, Libras, espaço físico, materiais em formatos acessíveis) e publicar o plano
  → Voz e participação (3.1/5): criar rodízio de facilitação e pauta aberta, com registro de quem falou e de quem ainda não falou
  → prática ainda não adotada (acessibilidade): Intérprete de Libras nos eventos grandes
  → prática ainda não adotada (participação): Pauta aberta com registro de falas
  → prática ainda não adotada (acolhimento): Horários variados para quem trabalha e cuida

Nota: o pulso resume percepções de quem respondeu; ele não substitui escuta qualitativa nem mede quem já saiu da comunidade. Leia as dimensões, não só a média.
```

## A página

![print da interface](assets/print.png)

Preto profundo com gradiente colorido, linha de pulso animada como herói,
dimensões em barras coloridas e práticas em cartões por categoria.

## Gráfico

![gráfico do pulso](assets/grafico.svg)

Gerado pelo próprio código (`./bin/ara271 grafico`), byte a byte determinístico.

## Como rodar

Pré-requisito: Go 1.22+ — só biblioteca padrão, zero dependências.

```bash
./bin/ara271 demo                     # relatório da demo offline
./bin/ara271 analisar exemplo/pulso.json
./bin/ara271 serve                    # http://127.0.0.1:2710
./bin/ara271 grafico assets/grafico.svg
make check                            # vet + testes + gráfico + demo + exemplo
```

### Formato da entrada

Veja [`exemplo/pulso.json`](exemplo/pulso.json): `comunidade`, `dimensoes`
(nome, nota de 0 a 5, respostas) e `praticas` (nome, categoria, adotada).

## API local

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok": true, "agente": "ara271", "porta": 2710}` |
| `GET /api/demo` | relatório completo da demo em JSON |
| `POST /api/analisar` | mesmo formato da entrada → relatório em JSON |

## Testes

```bash
go test ./... -count=1
```

Cobrem núcleo (índice, alertas, recomendações, categorias, mascaramento),
demo/gráfico determinísticos e o servidor (health, demo, página, POST, 400).

## Privacidade

Servidor só em `127.0.0.1`, sem rede externa, sem CDN, sem telemetria.
Dados da demo são fictícios; respostas reais da sua comunidade ficam no seu
arquivo JSON, na sua máquina.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
