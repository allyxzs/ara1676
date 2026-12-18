<p align="center"><img src="assets/logo.svg" width="120" alt="ara1676 logo"></p>

# ara1676 — Renewable Energy Lab

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

> Solar, wind and hydro output estimator — local, private, trilingual.

## What it does

Local-first solar, wind and hydro output estimator. Dark premium dashboard with a turbine and panel field hero, trilingual EN/PT/ES interface (English by default, choice saved), zero dependencies, standard library only.

- Records: **Capacity (kW)** × **Capacity factor (%)**, with totals, average, top record and share.
- Built-in calculator: **Daily energy estimate (kWh)** (kWh).
- Deterministic offline demo (fictional data, reference date 2026-12-18).

![print](assets/print.png)

![chart](assets/grafico.svg)

## Quick start

```sh
make check
make demo
make serve
```

Open http://127.0.0.1:16760 after `make serve`. CLI: `demo`, `analyze exemplo/items.json`, `grafico [path]`, `serve`, `--version`, `--lang en|pt|es`.

## Example (real demo output)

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

`GET /api/health`, `GET /api/demo`, `POST /api/analyze` with `{"items":[{"name":"x","value":1,"secondary":2}]}`.

## Tests

`make check` runs the full test suite (including trilingual checks), regenerates the chart and diffs it, and runs demo + analyze on the example.

## Privacy

Runs only on 127.0.0.1. No cloud, no telemetry, no external requests; your data never leaves this machine.

## Honest limits

Estimates ignore shading, losses and permitting; get a site survey and official rules before investing.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
