package main

import (
	"fmt"
	"html"
	"strings"
)

// graficoSVG renders cumulative distance per stop, deterministically.
func graficoSVG(route Route) string {
	height := 96 + len(route.Legs)*54
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 900 %d\" font-family=\"sans-serif\">\n", height)
	b.WriteString("<rect width=\"900\" height=\"100%\" fill=\"#211809\"/>\n")
	b.WriteString("<text x=\"40\" y=\"48\" font-size=\"26\" font-weight=\"bold\" fill=\"#f7f2ea\">ARA 1356 — Craft Guide · cumulative km</text>\n")
	maxKm := route.TotalKm
	if maxKm <= 0 {
		maxKm = 1
	}
	for i, leg := range route.Legs {
		y := 76 + i*54
		w := int(leg.Cumulative / maxKm * 460)
		color := "#e8a33d"
		if i%2 == 1 {
			color = "#f5d76e"
		}
		fmt.Fprintf(&b, "<text x=\"40\" y=\"%d\" font-size=\"16\" fill=\"#e8dccb\">%s</text>\n", y+20, html.EscapeString(leg.Stop.Name))
		fmt.Fprintf(&b, "<rect x=\"340\" y=\"%d\" width=\"%d\" height=\"26\" rx=\"8\" fill=\"%s\"/>\n", y, w, color)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" font-size=\"16\" font-weight=\"bold\" fill=\"#f7f2ea\">%.1f</text>\n", 352+w, y+20, leg.Cumulative)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
