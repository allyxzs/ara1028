# ARA 1028 — Guardián del Suelo

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="72" alt="ARA 1028 logo">

> Un vigía de terraza para tu suelo: cuatro riesgos en semáforos, prevención antes del daño.

## Qué hace

- Puntúa **erosión, salinización, compactación y contaminación** (0–100) desde pendiente, lluvia, materia orgánica, salinidad (CE), densidad aparente, cobertura e índice de contaminación.
- Matriz de riesgos en semáforos con nivel general de guardia, ordenada de peor a mejor.
- Plan de prevención generado desde las lecturas: cultivos de cobertura, terrazas, franjas de protección, drenaje/lixiviación, descompactación, materia orgánica, control de la fuente.
- Interfaz trilingüe (inglés por defecto, portugués, español) con preferencia guardada; los controles reevalúan en vivo vía la API local.

## Demo determinista

![Interfaz](assets/print.png)

Salida de la demo (real, de `./bin/ara{n} demo`):

```text
Soil Guardian demo (fictional plot, fixed reference): overall guard level 68 (high)
{
  "input": {
    "slopePct": 14,
    "rainfallMm": 920,
    "organicMatterPct": 1.8,
    "ecDsM": 3.4,
    "bulkDensity": 1.52,
    "coverPct": 38,
    "contaminantIndex": 0.32
  },
  "risks": [
    {
      "code": "erosion",
      "score": 88,
      "level": "critical"
    },
    {
      "code": "compaction",
      "score": 53,
      "level": "moderate"
    },
    {
      "code": "salinization",
      "score": 40,
      "level": "moderate"
    },
    {
      "code": "contamination",
      "score": 26,
      "level": "low"
    }
  ],
  "overall": 68,
  "level": "high",
  "actions": [
    "terraces",
    "buffer",
    "cover_crop",
    "leaching",
    "test_amend",
    "decompact",
    "organic",
    "monitor"
  ]
}
```

## Gráfico generado por el código

![grafico](assets/grafico.svg)

## Cómo ejecutar

Abre la interfaz (inglés por defecto; selector EN/PT/ES, preferencia guardada):

```sh
make serve        # http://127.0.0.1:10280
```

Línea de comando:

```sh
./bin/ara1028 demo
./bin/ara1028 avaliar exemplo/parcela-exemplo.json
./bin/ara1028 grafico assets/grafico.svg
./bin/ara1028 --version
```

Escrito en Go (solo biblioteca estándar). Entrada de ejemplo (`exemplo/parcela-exemplo.json`):

```json
{
  "slopePct": 14,
  "rainfallMm": 920,
  "organicMatterPct": 1.8,
  "ecDsM": 3.4,
  "bulkDensity": 1.52,
  "coverPct": 38,
  "contaminantIndex": 0.32
}
```

## API JSON local

| Endpoint | Descripción |
|---|---|
| `GET /api/health` | Vida + agente/puerto |
| `GET /api/demo` | Evaluación de la demo (parcela ficticia) |
| `POST /api/avaliar` | Evalúa una parcela desde las lecturas JSON anteriores |

## Pruebas

```sh
make check
```

`make check` ejecuta la suite completa (incluidas las comprobaciones trilingües: diccionarios EN/PT/ES con claves idénticas, selector + preferencia guardada y los tres README), regenera el gráfico y lo compara byte a byte, y ejecuta la demo y el comando principal con el ejemplo. Funciona sin conexión, solo biblioteca estándar.

## Privacidad

Se ejecuta solo en `127.0.0.1:10280`. Sin red externa, sin CDN, sin telemetría, sin cuenta. Tus datos nunca salen de esta máquina; la demo usa datos ficticios fijos y una fecha de referencia fija.

## Límites honestos

Heurística de cribado, no un diagnóstico de suelo: no sustituye el análisis de laboratorio, a un agrónomo ni la orientación ambiental oficial. Las puntuaciones son indicadores relativos para priorizar revisiones de campo y muestreo — nunca dosifiques enmiendas (yeso, cal, fertilizante) solo con esta herramienta.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
