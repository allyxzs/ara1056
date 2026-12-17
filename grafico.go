package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders catalog size per destination, deterministic byte-for-byte.
func ChartSVG() string {
	counts := CatalogCounts()
	labels := map[string]string{
		"recycle": "Recycle", "special": "Special drop-off", "compost": "Compost",
		"trash": "Trash", "reuse": "Reuse / donate",
	}
	colors := map[string]string{
		"recycle": "#34d399", "special": "#f87171", "compost": "#a3e635",
		"trash": "#94a3b8", "reuse": "#ffb340",
	}
	max := 1
	for _, c := range Categories {
		if counts[c] > max {
			max = counts[c]
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 440" role="img" aria-label="Catalog items by destination">` + "\n")
	b.WriteString(`<rect width="880" height="440" fill="#14100a"/><text x="40" y="48" font-family="monospace" font-size="24" font-weight="700" fill="#fff4e0">ARA 1056 — Catalog items by destination</text>` + "\n")
	b.WriteString(fmt.Sprintf(`<text x="40" y="78" font-family="monospace" font-size="14" fill="#d8b98a">%d items · aliases in EN/PT/ES · local rules vary</text>`+"\n", len(Catalog)))
	for i, c := range Categories {
		y := 108 + i*62
		w := float64(counts[c]) / float64(max) * 470
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#f3e2c7">%s</text>`, y+24, labels[c]))
		b.WriteString(fmt.Sprintf(`<rect x="260" y="%d" width="%.1f" height="36" rx="10" fill="%s"/>`, y, w, colors[c]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="18" font-weight="700" fill="#ffffff">%d</text>`+"\n", 274+w, y+25, counts[c]))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
