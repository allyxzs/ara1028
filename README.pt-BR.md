# ARA 1028 — Guardião de Solo

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="72" alt="ARA 1028 logo">

> Um vigia de terraço para o seu solo: quatro riscos em semáforos, prevenção antes do dano.

## O que faz

- Pontua **erosão, salinização, compactação e contaminação** (0–100) a partir de declividade, chuva, matéria orgânica, salinidade (CE), densidade aparente, cobertura e índice de contaminação.
- Matriz de riscos em semáforos com nível geral de guarda, ordenada do pior para o melhor.
- Plano de prevenção gerado das leituras: plantas de cobertura, terraços, faixas de proteção, drenagem/lixiviação, descompactação, matéria orgânica, controle da fonte.
- Interface trilíngue (inglês padrão, português, espanhol) com preferência salva; os controles reavaliam ao vivo pela API local.

## Demo determinística

![Interface](assets/print.png)

Saída da demo (real, de `./bin/ara{n} demo`):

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

## Gráfico gerado pelo código

![grafico](assets/grafico.svg)

## Como rodar

Abra a interface (inglês por padrão; seletor EN/PT/ES, preferência salva):

```sh
make serve        # http://127.0.0.1:10280
```

Linha de comando:

```sh
./bin/ara1028 demo
./bin/ara1028 avaliar exemplo/parcela-exemplo.json
./bin/ara1028 grafico assets/grafico.svg
./bin/ara1028 --version
```

Escrito em Go (só biblioteca padrão). Entrada de exemplo (`exemplo/parcela-exemplo.json`):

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

| Endpoint | Descrição |
|---|---|
| `GET /api/health` | Vida + agente/porta |
| `GET /api/demo` | Avaliação da demo (parcela fictícia) |
| `POST /api/avaliar` | Avalia uma parcela a partir das leituras JSON acima |

## Testes

```sh
make check
```

`make check` roda a suíte completa (incluindo as checagens trilíngues: dicionários EN/PT/ES com chaves idênticas, seletor + preferência salva e os três READMEs), regenera o gráfico e confere byte a byte, e roda a demo e o comando principal no exemplo. Funciona offline, só biblioteca padrão.

## Privacidade

Roda só em `127.0.0.1:10280`. Sem rede externa, sem CDN, sem telemetria, sem conta. Seus dados nunca saem desta máquina; a demo usa dados fictícios fixos e data de referência fixa.

## Limites honestos

Heurística de triagem, não diagnóstico de solo: não substitui análise de laboratório, agrônomo nem orientação ambiental oficial. As pontuações são indicadores relativos para priorizar checagens de campo e amostragem — nunca dose corretivos (gesso, calcário, adubo) só com esta ferramenta.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
