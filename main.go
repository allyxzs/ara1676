package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

const porta = 16760

func demoJSON() map[string]any {
	items := DemoItems()
	return map[string]any{"agent": "ara1676", "name": "Renewable Energy Lab", "reference_date": "2026-12-18", "items": items, "summary": Analyze(items)}
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "agente": "ara1676", "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(demoJSON())
	})
	mux.HandleFunc("/api/analyze", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", 405)
			return
		}
		var body struct{ Items []Item `json:"items"` }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		json.NewEncoder(w).Encode(Analyze(body.Items))
	})
	return mux
}

func main() {
	args := []string{}
	for _, a := range os.Args[1:] {
		if a == "--lang" {
			continue
		}
		args = append(args, a)
	}
	// drop the --lang value if present
	clean := []string{}
	for i := 0; i < len(args); i++ {
		if args[i] == "en" || args[i] == "pt" || args[i] == "es" {
			if i > 0 && (args[i-1] == "demo" || args[i-1] == "serve") {
				continue
			}
		}
		clean = append(clean, args[i])
	}
	args = clean
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1676 1.0.0")
	case "demo":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(demoJSON())
	case "analyze":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: analyze <items.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var body struct{ Items []Item `json:"items"` }
		if err := json.Unmarshal(data, &body); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(Analyze(body.Items))
	case "grafico":
		if len(args) > 1 {
			os.WriteFile(args[1], []byte(Grafico()), 0o644)
		} else {
			fmt.Print(Grafico())
		}
	case "serve":
		fmt.Printf("ara1676 Renewable Energy Lab at http://127.0.0.1:%d\n", porta)
		http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), handler())
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | analyze <file> | grafico [path] | serve | --version")
		os.Exit(2)
	}
}
