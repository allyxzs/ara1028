// ARA 1028 Soil Guardian — soil risk assessment core (stdlib only).
package main

import (
	"fmt"
	"math"
	"sort"
)

const versao = "1.0.0"
const portaPadrao = 10280

type Entrada struct {
	SlopePct         float64 `json:"slopePct"`
	RainfallMm       float64 `json:"rainfallMm"`
	OrganicMatterPct float64 `json:"organicMatterPct"`
	EcDsM            float64 `json:"ecDsM"`
	BulkDensity      float64 `json:"bulkDensity"`
	CoverPct         float64 `json:"coverPct"`
	ContaminantIndex float64 `json:"contaminantIndex"`
}

type Risco struct {
	Code  string `json:"code"`
	Score int    `json:"score"`
	Level string `json:"level"`
}

type Resultado struct {
	Input   Entrada  `json:"input"`
	Risks   []Risco  `json:"risks"`
	Overall int      `json:"overall"`
	Level   string   `json:"level"`
	Actions []string `json:"actions"`
}

func clamp(v float64) float64 { return math.Max(0, math.Min(100, v)) }
func nivel(s int) string {
	switch {
	case s < 35:
		return "low"
	case s < 60:
		return "moderate"
	case s < 80:
		return "high"
	default:
		return "critical"
	}
}

func validar(e Entrada) error {
	ranges := []struct {
		nome    string
		v, a, b float64
	}{
		{"slopePct", e.SlopePct, 0, 60}, {"rainfallMm", e.RainfallMm, 0, 3000},
		{"organicMatterPct", e.OrganicMatterPct, 0, 15}, {"ecDsM", e.EcDsM, 0, 20},
		{"bulkDensity", e.BulkDensity, 0.5, 2.2}, {"coverPct", e.CoverPct, 0, 100},
		{"contaminantIndex", e.ContaminantIndex, 0, 1},
	}
	for _, r := range ranges {
		if math.IsNaN(r.v) || r.v < r.a || r.v > r.b {
			return fmt.Errorf("%s out of range [%.2f, %.2f]: %v", r.nome, r.a, r.b, r.v)
		}
	}
	return nil
}

// Avaliar computes the four soil risks (0-100) and a prevention plan.
// Heuristic screening model — not a substitute for laboratory analysis.
func Avaliar(e Entrada) (Resultado, error) {
	if err := validar(e); err != nil {
		return Resultado{}, err
	}
	erosion := clamp(e.SlopePct*2.1 + e.RainfallMm/22 + (100-e.CoverPct)*0.34 - e.OrganicMatterPct*2.6)
	salin := clamp(e.EcDsM*15 + math.Max(0, 45-e.CoverPct)*0.25 - e.RainfallMm/70)
	compact := clamp((e.BulkDensity-0.95)*88 + math.Max(0, 3-e.OrganicMatterPct)*4.5 - e.CoverPct*0.08)
	contam := clamp(e.ContaminantIndex*78 + e.SlopePct*0.45 - e.CoverPct*0.14)
	raw := []struct {
		code  string
		score float64
	}{{"erosion", erosion}, {"salinization", salin}, {"compaction", compact}, {"contamination", contam}}
	res := Resultado{Input: e}
	sum, max := 0.0, 0.0
	for _, r := range raw {
		s := int(math.Round(r.score))
		res.Risks = append(res.Risks, Risco{r.code, s, nivel(s)})
		sum += r.score
		max = math.Max(max, r.score)
	}
	res.Overall = int(math.Round(0.45*max + 0.55*(sum/4)))
	res.Level = nivel(res.Overall)
	acts := map[string]bool{}
	add := func(a string) { acts[a] = true }
	if erosion >= 35 {
		add("cover_crop")
	}
	if erosion >= 55 && e.SlopePct >= 8 {
		add("terraces")
	}
	if erosion >= 45 || contam >= 45 {
		add("buffer")
	}
	if salin >= 35 {
		add("leaching")
		add("test_amend")
	}
	if compact >= 40 {
		add("decompact")
	}
	if e.OrganicMatterPct < 2.5 {
		add("organic")
	}
	if contam >= 35 {
		add("source")
	}
	add("monitor")
	order := []string{"source", "terraces", "buffer", "cover_crop", "leaching",
		"test_amend", "decompact", "organic", "monitor"}
	for _, a := range order {
		if acts[a] {
			res.Actions = append(res.Actions, a)
		}
	}
	sort.SliceStable(res.Risks, func(i, j int) bool { return res.Risks[i].Score > res.Risks[j].Score })
	return res, nil
}

func entradaDemo() Entrada {
	return Entrada{SlopePct: 14, RainfallMm: 920, OrganicMatterPct: 1.8, EcDsM: 3.4,
		BulkDensity: 1.52, CoverPct: 38, ContaminantIndex: 0.32}
}
