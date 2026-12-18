package main

import (
	"fmt"
	"strings"
)

// GraficoSVG renders a deterministic bar chart: SQM per demo site, Bortle on top.
func GraficoSVG() string {
	sites := DemoSites()
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 900 420" font-family="sans-serif">` + "\n")
	b.WriteString(`<rect width="900" height="420" fill="#0b1020"/>` + "\n")
	b.WriteString(`<text x="40" y="44" fill="#e8ecf8" font-size="24" font-weight="bold">Sky brightness (SQM) by site — darker is higher</text>` + "\n")
	for i, s := range sites {
		x := 70 + i*165
		h := (s.SQM - 17.0) / 5.5 * 260
		if h < 8 {
			h = 8
		}
		y := 350 - h
		fmt.Fprintf(&b, `<rect x="%d" y="%.1f" width="105" height="%.1f" rx="10" fill="#818cf8"/>`+"\n", x, y, h)
		fmt.Fprintf(&b, `<text x="%d" y="%.1f" fill="#e0e7ff" font-size="17" font-weight="bold" text-anchor="middle">%.2f</text>`+"\n", x+52, y-28, s.SQM)
		fmt.Fprintf(&b, `<text x="%d" y="%.1f" fill="#a5b4fc" font-size="15" text-anchor="middle">Bortle %d</text>`+"\n", x+52, y-8, BortleFromSQM(s.SQM))
		name := s.Site
		if len(name) > 20 {
			name = name[:20]
		}
		fmt.Fprintf(&b, `<text x="%d" y="376" fill="#9aa7c7" font-size="14" text-anchor="middle">%s</text>`+"\n", x+52, name)
	}
	b.WriteString(`<line x1="40" y1="350" x2="870" y2="350" stroke="#818cf8" stroke-width="3"/>` + "\n</svg>\n")
	return b.String()
}
