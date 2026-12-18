package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// ara1676 — Renewable Energy Lab: solar, wind and hydro output estimator.
// Local-first, standard library only. Demo data is fictional and fixed
// (reference date 2026-12-18) so output is deterministic offline.

type Item struct {
	Name      string  `json:"name"`
	Value     float64 `json:"value"`     // Capacity (kW)
	Secondary float64 `json:"secondary"` // Capacity factor (%)
}

type Summary struct {
	Agent            string  `json:"agent"`
	Count            int     `json:"count"`
	Total            float64 `json:"total"`
	Average          float64 `json:"average"`
	Top              string  `json:"top"`
	TopValue         float64 `json:"top_value"`
	TopSharePct      float64 `json:"top_share_pct"`
	SecondaryAverage float64 `json:"secondary_average"`
	ReferenceDate    string  `json:"reference_date"`
}

func DemoItems() []Item {
	return []Item{
	{Name: "Rooftop solar", Value: 6, Secondary: 18},
	{Name: "Community solar", Value: 120, Secondary: 21},
	{Name: "Small wind turbine", Value: 10, Secondary: 28},
	{Name: "Micro hydro", Value: 15, Secondary: 52},
	{Name: "Solar + storage", Value: 8, Secondary: 24},
	{Name: "Agri-voltaics", Value: 80, Secondary: 19},
	}
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// Analyze summarizes records: total, average, top record and its share.
func Analyze(items []Item) Summary {
	s := Summary{Agent: "ara1676", Count: len(items), ReferenceDate: "2026-12-18"}
	if len(items) == 0 {
		return s
	}
	sorted := append([]Item(nil), items...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Value > sorted[j].Value })
	var total, sec float64
	for _, it := range items {
		total += it.Value
		sec += it.Secondary
	}
	s.Total = round2(total)
	s.Average = round2(total / float64(len(items)))
	s.SecondaryAverage = round2(sec / float64(len(items)))
	s.Top = sorted[0].Name
	s.TopValue = sorted[0].Value
	if total > 0 {
		s.TopSharePct = math.Round(sorted[0].Value/total*1000) / 10
	}
	return s
}

// Helper computes: Daily energy estimate (kWh) (kWh), from Capacity (kW) (a) and Equivalent full hours (b).
func Helper(a, b float64) float64 {
	
	return a * b * 0.85
}

// Level classifies a helper result: low / moderate / high.
func Level(v float64) string {
	switch {
	case v < 20:
		return "low"
	case v < 80:
		return "moderate"
	default:
		return "high"
	}
}

// Grafico renders a deterministic SVG bar chart of the demo records.
func Grafico() string {
	items := DemoItems()
	mx := 0.0
	for _, it := range items {
		if it.Value > mx {
			mx = it.Value
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="760" height="340" viewBox="0 0 760 340"><rect width="760" height="340" fill="#070a12"/>`)
	fmt.Fprintf(&b, `<text x="30" y="38" fill="#fff" font-size="24" font-family="sans-serif">ara1676 — Renewable Energy Lab</text><text x="30" y="62" fill="#818cf8" font-size="15" font-family="sans-serif">Capacity (kW)</text>`)
	for i, it := range items {
		hgt := it.Value / mx * 220
		x := 70 + i*105
		name := it.Name
		if len(name) > 16 {
			name = name[:16]
		}
		fmt.Fprintf(&b, `<rect x="%d" y="%.1f" width="62" height="%.1f" rx="8" fill="#818cf8"/><text x="%d" y="302" fill="#dbe7ff" font-size="12" text-anchor="middle">%s</text><text x="%d" y="%.1f" fill="#fff" font-size="14" text-anchor="middle">%v</text>`,
			x, 280-hgt, hgt, x+31, name, x+31, 268-hgt, trimNum(it.Value))
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func trimNum(v float64) string {
	if v == math.Trunc(v) {
		return fmt.Sprintf("%d", int64(v))
	}
	return fmt.Sprintf("%v", v)
}
