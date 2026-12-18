package main

import "fmt"

func GraficoSVG(res JamResult) string {
	maxv := 1.0
	for _, r := range res.Chart {
		if v := r[1].(float64); v > maxv {
			maxv = v
		}
	}
	h := 90 + len(res.Chart)*54
	out := fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 %d\" font-family=\"sans-serif\">\n", h)
	out += fmt.Sprintf("<rect width=\"760\" height=\"%d\" fill=\"#0b1220\"/>\n", h)
	out += "<text x=\"32\" y=\"44\" fill=\"#eef4fb\" font-size=\"24\" font-weight=\"bold\">ARA 1932 · grams per component</text>\n"
	for i, r := range res.Chart {
		y := 72 + i*54
		val := r[1].(float64)
		wdt := val / maxv * 380
		out += fmt.Sprintf("<text x=\"32\" y=\"%d\" fill=\"#c8d6e4\" font-size=\"16\">%s</text>\n", y+20, r[0])
		out += fmt.Sprintf("<rect x=\"300\" y=\"%d\" width=\"%.1f\" height=\"26\" rx=\"13\" fill=\"%s\"/>\n", y, wdt, r[2])
		out += fmt.Sprintf("<text x=\"%.1f\" y=\"%d\" fill=\"#eef4fb\" font-size=\"16\" font-weight=\"bold\">%.0f g</text>\n", 312+wdt, y+20, val)
	}
	out += "</svg>\n"
	return out
}
