package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestDemoAnalyze(t *testing.T) {
	s := Analyze(DemoItems())
	if s.Count != 6 || s.Top == "" || s.Total <= 0 {
		t.Fatalf("bad summary %+v", s)
	}
}
func TestAnalyzeEmpty(t *testing.T) {
	if Analyze(nil).Count != 0 {
		t.Fatal("empty should count 0")
	}
}
func TestHelper(t *testing.T) {
	if math.Abs(Helper(10, 5)-42.5) > 0.001 {
		t.Fatalf("helper=%v want 42.5", Helper(10, 5))
	}
}
func TestLevel(t *testing.T) {
	if Level(0) != "low" && 20 > 0 {
		t.Fatal("level low")
	}
	if Level(1e9) != "high" {
		t.Fatal("level high")
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if Grafico() != Grafico() || !strings.Contains(Grafico(), "<svg") {
		t.Fatal("grafico not deterministic svg")
	}
}
func TestTrilingual(t *testing.T) {
	for _, needle := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1676-lang"} {
		if !strings.Contains(paginaHTML, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(b), "README.pt-BR.md") || !strings.Contains(string(b), "README.es.md") {
			t.Fatalf("readme %s not trilingual-linked", f)
		}
	}
}
