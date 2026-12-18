package main

import (
	"fmt"
	"html"
	"strings"
)

// ChartSVG renders a deterministic priority bar chart.
func ChartSVG(apps []Application) string {
	sum, err := Analyze(apps)
	if err != nil {
		sum, _ = Analyze(demoApplications)
	}
	var b strings.Builder
	h := 110 + len(sum.Applications)*52
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 980 %d"><rect width="980" height="%d" rx="24" fill="#070b14"/>`, h, h)
	b.WriteString(`<text x="30" y="42" font-family="system-ui" font-size="24" font-weight="700" fill="#f8fafc">ARA 2088 — priority by application</text>`)
	for i, s := range sum.Applications {
		y := 70 + i*52
		w := int(520 * s.Priority / 100)
		fmt.Fprintf(&b, `<text x="30" y="%d" font-family="system-ui" font-size="16" fill="#e2e8f0">%s</text><rect x="360" y="%d" width="%d" height="30" rx="9" fill="#c084fc"/><text x="%d" y="%d" font-family="system-ui" font-size="16" fill="#f8fafc">%.1f</text>`,
			y+22, html.EscapeString(s.Name), y, w, 372+w, y+22, s.Priority)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
