package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemoRiscos(t *testing.T) {
	res, err := Avaliar(entradaDemo())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Risks) != 4 || res.Overall <= 0 || res.Overall > 100 {
		t.Fatalf("resultado inesperado: %+v", res)
	}
	for i := 1; i < len(res.Risks); i++ {
		if res.Risks[i-1].Score < res.Risks[i].Score {
			t.Fatal("riscos não ordenados")
		}
	}
	if len(res.Actions) == 0 || res.Actions[len(res.Actions)-1] != "monitor" {
		t.Fatalf("ações: %v", res.Actions)
	}
}

func TestSoloSaudavelBaixo(t *testing.T) {
	res, err := Avaliar(Entrada{SlopePct: 1, RainfallMm: 800, OrganicMatterPct: 5,
		EcDsM: 0.4, BulkDensity: 1.1, CoverPct: 95, ContaminantIndex: 0.02})
	if err != nil || res.Level != "low" {
		t.Fatalf("esperava low: %+v %v", res, err)
	}
}

func TestValidacao(t *testing.T) {
	e := entradaDemo()
	e.CoverPct = 140
	if _, err := Avaliar(e); err == nil {
		t.Fatal("esperava erro de validação")
	}
}

func TestAPI(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if !strings.Contains(rec.Body.String(), `"agente":"ara1028"`) ||
		!strings.Contains(rec.Body.String(), `"porta":10280`) {
		t.Fatalf("health: %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var res Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || len(res.Risks) != 4 {
		t.Fatalf("demo: %v", err)
	}
	rec = httptest.NewRecorder()
	body := `{"slopePct":20,"rainfallMm":1000,"organicMatterPct":1,"ecDsM":5,"bulkDensity":1.7,"coverPct":20,"contaminantIndex":0.8}`
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/avaliar", strings.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST status %d", rec.Code)
	}
}

func TestTrilingue(t *testing.T) {
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"localStorage", "Soil Guardian", "Guardião de Solo", "Guardián del Suelo"} {
		if !strings.Contains(paginaHTML, s) {
			t.Fatalf("página sem %q", s)
		}
	}
	// Extract the I18N JSON and check identical key sets in en/pt/es.
	start := strings.Index(paginaHTML, "const I18N = ")
	end := strings.Index(paginaHTML[start:], ";\nconst KEY")
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(paginaHTML[start+len("const I18N = "):start+end]), &dicts); err != nil {
		t.Fatal(err)
	}
	if len(dicts) != 3 {
		t.Fatalf("idiomas: %d", len(dicts))
	}
	for _, lg := range []string{"pt", "es"} {
		if len(dicts[lg]) != len(dicts["en"]) {
			t.Fatalf("chaves %s=%d en=%d", lg, len(dicts[lg]), len(dicts["en"]))
		}
		for k := range dicts["en"] {
			if dicts[lg][k] == "" {
				t.Fatalf("chave %s vazia em %s", k, lg)
			}
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(data), link) {
				t.Fatalf("%s sem link %s", f, link)
			}
		}
	}
	_ = regexp.MustCompile
}

func TestGraficoDeterministico(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "erosion") {
		t.Fatal("grafico não determinístico")
	}
}
