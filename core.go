package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Application is one synthetic-biology application in the atlas.
type Application struct {
	Name        string  `json:"name"`
	Sector      string  `json:"sector"`
	Chassis     string  `json:"chassis"`
	Containment int     `json:"containment"`
	Benefit     float64 `json:"benefit"`
	Maturity    float64 `json:"maturity"`
	Biosafety   float64 `json:"biosafety"`
	DualUse     float64 `json:"dual_use"`
}

// Scored pairs an application with its priority and verdict.
type Scored struct {
	Application
	Priority float64 `json:"priority"`
	Verdict  string  `json:"verdict"`
}

// Item is the generic card/node shape used by the web UI.
type Item struct {
	Name   string  `json:"name"`
	Meta   string  `json:"meta"`
	Detail string  `json:"detail"`
	Score  float64 `json:"score"`
}

// Summary is the atlas result returned by the CLI and API.
type Summary struct {
	Count           int            `json:"count"`
	AvgBenefit      float64        `json:"avg_benefit"`
	AvgBiosafety    float64        `json:"avg_biosafety"`
	GovernanceFlags int            `json:"governance_flags"`
	BySector        map[string]int `json:"by_sector"`
	ByContainment   map[string]int `json:"by_containment"`
	Best            string         `json:"best"`
	K1              string         `json:"k1"`
	K2              string         `json:"k2"`
	K3              string         `json:"k3"`
	K4              string         `json:"k4"`
	Items           []Item         `json:"items"`
	Applications    []Scored       `json:"applications"`
}

var demoApplications = []Application{
	{Name: "Nitrogen-fixing soil microbes", Sector: "agriculture", Chassis: "soil bacteria", Containment: 2, Benefit: 88, Maturity: 6, Biosafety: 81, DualUse: 24},
	{Name: "Lab-grown insulin yeast", Sector: "medicine", Chassis: "yeast", Containment: 2, Benefit: 94, Maturity: 9, Biosafety: 92, DualUse: 31},
	{Name: "Plastic-eating enzyme vats", Sector: "materials", Chassis: "enzyme system", Containment: 1, Benefit: 76, Maturity: 5, Biosafety: 89, DualUse: 18},
	{Name: "Mosquito gene-drive study", Sector: "public health", Chassis: "mosquito", Containment: 3, Benefit: 83, Maturity: 4, Biosafety: 57, DualUse: 78},
	{Name: "Carbon-capture algae ponds", Sector: "climate", Chassis: "algae", Containment: 2, Benefit: 85, Maturity: 5, Biosafety: 74, DualUse: 22},
	{Name: "Biosensor water sentinels", Sector: "environment", Chassis: "bacteria", Containment: 1, Benefit: 79, Maturity: 7, Biosafety: 86, DualUse: 35},
	{Name: "Self-healing concrete spores", Sector: "materials", Chassis: "spores", Containment: 1, Benefit: 71, Maturity: 6, Biosafety: 90, DualUse: 12},
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// Priority weighs benefit, biosafety and maturity against dual-use concern.
func Priority(app Application) float64 {
	raw := 0.45*app.Benefit + 0.30*app.Biosafety + 0.25*(app.Maturity/9*100) - 0.35*app.DualUse
	if raw < 0 {
		raw = 0
	}
	if raw > 100 {
		raw = 100
	}
	return round1(raw)
}

// Verdict is a cautious planning tier, never an approval.
func Verdict(app Application, priority float64) string {
	switch {
	case app.DualUse >= 75:
		return "governance review first"
	case priority >= 70:
		return "pilot candidate"
	case priority >= 50:
		return "contained development"
	default:
		return "watchlist"
	}
}

func validate(apps []Application) error {
	if len(apps) == 0 {
		return fmt.Errorf("applications must be non-empty")
	}
	for _, app := range apps {
		if strings.TrimSpace(app.Name) == "" || strings.TrimSpace(app.Sector) == "" || strings.TrimSpace(app.Chassis) == "" {
			return fmt.Errorf("name, sector and chassis must be non-empty")
		}
		if app.Containment < 1 || app.Containment > 4 {
			return fmt.Errorf("containment must be 1..4 for %s", app.Name)
		}
		for key, v := range map[string]float64{"benefit": app.Benefit, "biosafety": app.Biosafety, "dual_use": app.DualUse} {
			if v < 0 || v > 100 {
				return fmt.Errorf("%s must be 0..100 for %s", key, app.Name)
			}
		}
		if app.Maturity < 1 || app.Maturity > 9 {
			return fmt.Errorf("maturity must be 1..9 for %s", app.Name)
		}
	}
	return nil
}

// Analyze builds the atlas summary.
func Analyze(apps []Application) (Summary, error) {
	if err := validate(apps); err != nil {
		return Summary{}, err
	}
	scored := make([]Scored, 0, len(apps))
	bySector := map[string]int{}
	byContainment := map[string]int{}
	var benefit, biosafety float64
	flags := 0
	for _, app := range apps {
		p := Priority(app)
		scored = append(scored, Scored{Application: app, Priority: p, Verdict: Verdict(app, p)})
		bySector[app.Sector]++
		byContainment[fmt.Sprint(app.Containment)]++
		benefit += app.Benefit
		biosafety += app.Biosafety
		if app.DualUse >= 75 {
			flags++
		}
	}
	sort.Slice(scored, func(i, j int) bool {
		if scored[i].Priority != scored[j].Priority {
			return scored[i].Priority > scored[j].Priority
		}
		return scored[i].Name < scored[j].Name
	})
	items := make([]Item, 0, len(scored))
	for _, s := range scored {
		items = append(items, Item{Name: s.Name, Meta: s.Sector + " · " + s.Chassis,
			Detail: fmt.Sprintf("%.0f · %.0f · BSL-%d", s.Benefit, s.Biosafety, s.Containment), Score: s.Priority})
	}
	sum := Summary{Count: len(apps), AvgBenefit: round1(benefit / float64(len(apps))),
		AvgBiosafety: round1(biosafety / float64(len(apps))), GovernanceFlags: flags,
		BySector: bySector, ByContainment: byContainment, Best: scored[0].Name,
		Items: items, Applications: scored}
	sum.K1 = fmt.Sprint(sum.Count)
	sum.K2 = fmt.Sprintf("%.1f", sum.AvgBenefit)
	sum.K3 = fmt.Sprintf("%.1f", sum.AvgBiosafety)
	sum.K4 = fmt.Sprint(flags)
	return sum, nil
}

func report(sum Summary, lang string, demo bool) string {
	head := map[string]string{"en": "ARA 2088 — Synthetic Biology Futures Atlas",
		"pt": "ARA 2088 — Atlas de Futuros da Biologia Sintética",
		"es": "ARA 2088 — Atlas de Futuros de la Biología Sintética"}[lang]
	if demo {
		head += " (demo, 2026-12-18)"
	}
	lines := []string{head}
	for _, s := range sum.Applications {
		lines = append(lines, fmt.Sprintf("- %-32s priority %5.1f  benefit %3.0f  biosafety %3.0f  BSL-%d  %s",
			s.Name, s.Priority, s.Benefit, s.Biosafety, s.Containment, s.Verdict))
	}
	lines = append(lines, fmt.Sprintf("%d applications · avg benefit %.1f · avg biosafety %.1f · governance flags %d",
		sum.Count, sum.AvgBenefit, sum.AvgBiosafety, sum.GovernanceFlags))
	return strings.Join(lines, "\n")
}
