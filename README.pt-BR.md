<p align="center"><img src="assets/demo.gif" alt="ARA 1932 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1932 logo" width="120"></p>

# ARA 1932 — Planejador de Geleias e Conservas

**Proporções de fruta, açúcar e pectina com conta de potes — uma prateleira de despensa só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1932/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1932 planeja um lote de geleia ou conserva: açúcar pela sua proporção, pectina adicionada por tipo (nenhuma, comum, baixo açúcar), limão para acidez, rendimento após evaporação, quantos potes esterilizar e o ponto de gel — com avisos quando o açúcar é baixo demais para ponto e conservação seguros.

- Interface escura premium única: prateleira de potes de geleia
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo offline determinística, gráfico SVG do próprio código
- Planejador de pectina pelo nível natural da fruta
- Conta de potes com margem de espaço de cabeça

## Interface

![ARA 1932](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1932 demo
./bin/ara1932 jam exemplo/geleia.json
./bin/ara1932 grafico assets/grafico.svg
./bin/ara1932 serve   # http://127.0.0.1:19320
make check
```

## Demo determinística

```text
ARA 1932 — Preserves and Jam Planner (demo, 2026-12-18)
strawberry jam · 1000 g fruit · sugar 650 g · yield 1378 g · 5 jars · set 104.5 C
Fruit · strawberry           1000 g         natural pectin: low · low acid: lemon juice helps the set
Sugar                        650 g          ratio 0.65 of fruit weight
Added pectin · regular       8 g            mix with part of the sugar to avoid clumps
Lemon juice                  30 ml          acidity for set and brightness
Cooked yield                 1378 g         after ~18% evaporation
Jars to sterilize            5 × 250 ml     fill to 90%, 6 mm headspace
Gel set point                104.5 °C       or a wrinkle on a frozen plate
Cook time estimate           18 min         rolling boil, stir to prevent scorching
! Planning estimate only: use a tested recipe and official canning guidance for shelf-stable jars; when in doubt refrigerate or freeze.
```

## Exemplo de entrada

[`exemplo/geleia.json`](exemplo/geleia.json) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1932","porta":19320}` — verificação de saúde |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/jam` | análise principal (corpo JSON) |

## Testes

```bash
make check
```

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:19320`, sem rede externa, sem CDN, sem telemetria. Seus dados nunca saem da sua máquina.

## Limites honestos

Nota de segurança alimentar: as proporções aqui são estimativas de planejamento e não substituem receitas testadas nem orientação oficial de conservas (ex.: USDA / extensão local). Use receitas testadas, espaço de cabeça e tempos de processamento corretos para potes de prateleira; na dúvida, refrigere ou congele.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
