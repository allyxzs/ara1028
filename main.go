// ARA 1028 Soil Guardian — CLI + local web server (127.0.0.1:10280).
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

var resumos = map[string]string{
	"en": "Soil Guardian demo (fictional plot, fixed reference): overall guard level",
	"pt": "Demo do Guardião de Solo (parcela fictícia, referência fixa): nível geral de guarda",
	"es": "Demo del Guardián del Suelo (parcela ficticia, referencia fija): nivel general de guardia",
}

func imprimir(res Resultado, lang string) {
	if s, ok := resumos[lang]; ok {
		fmt.Printf("%s %d (%s)\n", s, res.Overall, res.Level)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(res)
}

func lerEntrada(path string) (Entrada, error) {
	var e Entrada
	data, err := os.ReadFile(path)
	if err != nil {
		return e, err
	}
	if err := json.Unmarshal(data, &e); err != nil {
		return e, fmt.Errorf("invalid JSON: %w", err)
	}
	return e, nil
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"ok":true,"agente":"ara1028","porta":%d}`, portaPadrao)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		res, _ := Avaliar(entradaDemo())
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(res)
	})
	mux.HandleFunc("/api/avaliar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, `{"error":"POST only"}`, http.StatusMethodNotAllowed)
			return
		}
		var e Entrada
		dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
		if err := dec.Decode(&e); err != nil {
			http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
			return
		}
		res, err := Avaliar(e)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(res)
	})
	return mux
}

func uso() {
	fmt.Fprintln(os.Stderr, "usage: ara1028 demo|avaliar <file.json>|grafico [path]|serve [--version] [--lang en|pt|es]")
}

func main() {
	args := os.Args[1:]
	lang := "en"
	var rest []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			i++
		} else {
			rest = append(rest, args[i])
		}
	}
	if len(rest) == 0 {
		uso()
		os.Exit(2)
	}
	switch rest[0] {
	case "--version", "version":
		fmt.Println("ara1028", versao)
	case "demo":
		res, err := Avaliar(entradaDemo())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		imprimir(res, lang)
	case "avaliar":
		if len(rest) < 2 {
			uso()
			os.Exit(2)
		}
		e, err := lerEntrada(rest[1])
		if err == nil {
			var res Resultado
			res, err = Avaliar(e)
			if err == nil {
				imprimir(res, lang)
				return
			}
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	case "grafico":
		out := "assets/grafico.svg"
		if len(rest) > 1 {
			out = rest[1]
		}
		if err := os.WriteFile(out, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("grafico:", out)
	case "serve":
		addr := fmt.Sprintf("127.0.0.1:%d", portaPadrao)
		fmt.Println("ARA 1028 Soil Guardian at http://" + addr)
		if err := http.ListenAndServe(addr, handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		uso()
		os.Exit(2)
	}
}
