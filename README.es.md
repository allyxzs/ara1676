<p align="center"><img src="assets/logo.svg" width="120" alt="ara1676 logo"></p>

# ara1676 — Laboratorio de Energía Renovable

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

> Estimador de generación solar, eólica e hidroeléctrica — local, private, trilingual.

## Qué hace

Estimador de generación solar, eólica e hidroeléctrica local y privado. Panel oscuro premium con héroe «turbine and panel field», interfaz trilingüe EN/PT/ES (inglés por defecto, elección guardada), cero dependencias, solo biblioteca estándar.

- Records: **Capacity (kW)** × **Capacity factor (%)**, with totals, average, top record and share.
- Built-in calculator: **Daily energy estimate (kWh)** (kWh).
- Deterministic offline demo (fictional data, reference date 2026-12-18).

![print](assets/print.png)

![chart](assets/grafico.svg)

## Cómo ejecutarlo

```sh
make check
make demo
make serve
```

Abre http://127.0.0.1:16760 tras `make serve`. CLI: `demo`, `analyze exemplo/items.json`, `grafico [ruta]`, `serve`, `--version`, `--lang en|pt|es`.

## Ejemplo (salida real de la demo)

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

`GET /api/health`, `GET /api/demo`, `POST /api/analyze` con `{"items":[{"name":"x","value":1,"secondary":2}]}`.

## Pruebas

`make check` ejecuta todas las pruebas (incluidas las trilingües), regenera el gráfico y verifica el diff, y corre demo + analyze en el ejemplo.

## Privacidad

Funciona solo en 127.0.0.1. Sin nube, sin telemetría, sin peticiones externas; tus datos no salen de esta máquina.

## Límites honestos

Las estimaciones ignoran sombras, pérdidas y permisos; haz un estudio del sitio y consulta las reglas oficiales antes de invertir.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
