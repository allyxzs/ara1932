<p align="center"><img src="assets/demo.gif" alt="ARA 1932 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1932 logo" width="120"></p>

# ARA 1932 — Planificador de Mermeladas y Conservas

**Proporciones de fruta, azúcar y pectina con cálculo de frascos — una estante de despensa solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1932/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1932 planifica un lote de mermelada o conserva: azúcar según tu proporción, pectina añadida por tipo (ninguna, regular, bajo azúcar), limón para la acidez, rendimiento tras la evaporación, cuántos frascos esterilizar y el punto de gel, con avisos cuando el azúcar es demasiado bajo para un punto y conservación seguros.

- Interfaz oscura premium única: estante de frascos de mermelada
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo sin conexión determinista, gráfico SVG del propio código
- Planificador de pectina según el nivel natural de la fruta
- Cálculo de frascos con margen de espacio de cabeza

## Interfaz

![ARA 1932](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara1932 demo
./bin/ara1932 jam exemplo/geleia.json
./bin/ara1932 grafico assets/grafico.svg
./bin/ara1932 serve   # http://127.0.0.1:19320
make check
```

## Demo determinista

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

## Ejemplo de entrada

[`exemplo/geleia.json`](exemplo/geleia.json) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1932","porta":19320}` — comprobación de salud |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/jam` | análisis principal (cuerpo JSON) |

## Pruebas

```bash
make check
```

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:19320`, sin red externa, sin CDN, sin telemetría. Tus datos nunca salen de tu máquina.

## Límites honestos

Nota de seguridad alimentaria: las proporciones aquí son estimaciones de planificación y no sustituyen recetas probadas ni la guía oficial de conservas (p. ej. USDA / extensión local). Usa recetas probadas, espacio de cabeza y tiempos de proceso correctos para frascos de estante; ante la duda, refrigera o congela.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Ver [LICENSE](LICENSE).
