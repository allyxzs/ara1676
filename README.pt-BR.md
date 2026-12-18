<p align="center"><img src="assets/logo.svg" width="120" alt="ara1676 logo"></p>

# ara1676 — Laboratório de Energia Renovável

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

> Estimador de geração solar, eólica e hidrelétrica — local, private, trilingual.

## O que faz

Estimador de geração solar, eólica e hidrelétrica local e privado. Dashboard escuro premium com herói “turbine and panel field”, interface trilíngue EN/PT/ES (inglês padrão, escolha salva), zero dependências, só biblioteca padrão.

- Records: **Capacity (kW)** × **Capacity factor (%)**, with totals, average, top record and share.
- Built-in calculator: **Daily energy estimate (kWh)** (kWh).
- Deterministic offline demo (fictional data, reference date 2026-12-18).

![print](assets/print.png)

![chart](assets/grafico.svg)

## Como rodar

```sh
make check
make demo
make serve
```

Abra http://127.0.0.1:16760 após `make serve`. CLI: `demo`, `analyze exemplo/items.json`, `grafico [caminho]`, `serve`, `--version`, `--lang en|pt|es`.

## Exemplo (saída real da demo)

```json
{
  "agent": "ara1676",
  "name": "Renewable Energy Lab",
  "reference_date": "2026-12-18",
  "items": [
    {
      "name": "Rooftop solar",
      "value": 6,
      "secondary": 18
    },
    {
      "name": "Community solar",
      "value": 120,
      "secondary": 21
    },
    {
      "name": "Small wind turbine",
      "value": 10,
      "secondary": 28
    },
    {
      "name": "Micro hydro",
      "value": 15,
      "secondary": 52
    },
    {
      "name": "Solar + storage",
      "value": 8,
      "secondary": 24
    },
    {
      "name": "Agri-voltaics",
      "value": 80,
      "secondary": 19
    }
  ],
  "summary": {
    "agent": "ara1676",
    "count": 6,
    "total": 239,
    "average": 39.83,
    "top": "Community solar",
    "top_value": 120,
    "top_share_pct": 50.2,
    "secondary_average": 27.0,
    "reference_date": "2026-12-18"
  }
}
```

## API

`GET /api/health`, `GET /api/demo`, `POST /api/analyze` com `{"items":[{"name":"x","value":1,"secondary":2}]}`.

## Testes

`make check` roda todos os testes (incluindo os trilíngues), regenera o gráfico e confere o diff, e executa demo + analyze no exemplo.

## Privacidade

Roda só em 127.0.0.1. Sem nuvem, sem telemetria, sem requisições externas; seus dados não saem desta máquina.

## Limites honestos

Estimativas ignoram sombreamento, perdas e licenças; faça vistoria do local e consulte regras oficiais antes de investir.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
