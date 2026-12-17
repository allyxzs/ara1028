package main

import (
	"fmt"
	"strings"
)

// GraficoSVG renders the demo risk bars; deterministic byte for byte.
func GraficoSVG() string {
	res, _ := Avaliar(entradaDemo())
	colors := map[string]string{"low": "#5fd97a", "moderate": "#ffb03c",
		"high": "#ff7a3c", "critical": "#ff4d4d"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 420" role="img" aria-label="Soil risks">` + "\n")
	b.WriteString(`<rect width="760" height="420" rx="24" fill="#0b0f14"/>` + "\n")
	b.WriteString(`<text x="36" y="52" fill="#eef4f8" font-family="sans-serif" font-size="26" font-weight="700">ARA 1028 · Soil Guardian — demo risks</text>` + "\n")
	for i, r := range res.Risks {
		y := 96 + i*76
		w := r.Score * 5
		fmt.Fprintf(&b, `<text x="36" y="%d" fill="#a8b6c2" font-family="sans-serif" font-size="19">%s</text>`+"\n", y+24, r.Code)
		fmt.Fprintf(&b, `<rect x="210" y="%d" width="500" height="30" rx="15" fill="#ffffff22"/>`+"\n", y)
		fmt.Fprintf(&b, `<rect x="210" y="%d" width="%d" height="30" rx="15" fill="%s"/>`+"\n", y, w, colors[r.Level])
		fmt.Fprintf(&b, `<text x="722" y="%d" fill="#eef4f8" font-family="sans-serif" font-size="20" font-weight="700" text-anchor="end">%d</text>`+"\n", y+24, r.Score)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
