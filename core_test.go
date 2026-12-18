package main

import (
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"
)

func TestDemoSummary(t *testing.T) {
	sum, err := Analyze(demoApplications)
	if err != nil {
		t.Fatal(err)
	}
	if sum.Count != 7 || sum.GovernanceFlags != 1 || sum.Best != "Lab-grown insulin yeast" {
		t.Fatalf("unexpected summary: %+v", sum)
	}
	if math.Abs(sum.AvgBenefit-82.3) > 0.01 || math.Abs(sum.AvgBiosafety-81.3) > 0.01 {
		t.Fatalf("averages: %.1f %.1f", sum.AvgBenefit, sum.AvgBiosafety)
	}
	if sum.BySector["materials"] != 2 || sum.ByContainment["1"] != 3 {
		t.Fatalf("counts: %v %v", sum.BySector, sum.ByContainment)
	}
}

func TestPriorityAndVerdicts(t *testing.T) {
	if p := Priority(demoApplications[1]); math.Abs(p-84.1) > 0.11 {
		t.Fatalf("insulin priority %.1f", p)
	}
	if v := Verdict(demoApplications[3], Priority(demoApplications[3])); v != "governance review first" {
		t.Fatalf("mosquito verdict %s", v)
	}
	if v := Verdict(demoApplications[1], Priority(demoApplications[1])); v != "pilot candidate" {
		t.Fatalf("insulin verdict %s", v)
	}
}

func TestValidationErrors(t *testing.T) {
	if _, err := Analyze(nil); err == nil {
		t.Fatal("empty should fail")
	}
	bad := []Application{demoApplications[0]}
	bad[0].Containment = 9
	if _, err := Analyze(bad); err == nil {
		t.Fatal("containment should fail")
	}
	bad[0] = demoApplications[0]
	bad[0].DualUse = 101
	if _, err := Analyze(bad); err == nil {
		t.Fatal("dual_use should fail")
	}
}

func TestChartDeterministic(t *testing.T) {
	if ChartSVG(demoApplications) != ChartSVG(demoApplications) {
		t.Fatal("chart not deterministic")
	}
	if !strings.Contains(ChartSVG(demoApplications), "Lab-grown insulin yeast") {
		t.Fatal("chart missing best application")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{`"en":`, `"pt":`, `"es":`, "localStorage", "ara2088-lang",
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
	for _, key := range []string{"title", "subtitle", "hero", "indicators", "cards", "analyze", "limits"} {
		if c := strings.Count(pageHTML, `"`+key+`":`); c != 3 {
			t.Fatalf("key %s count %d", key, c)
		}
	}
}

func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(raw), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}

func TestExampleFile(t *testing.T) {
	apps, err := load("exemplo/aplicacoes.json")
	if err != nil {
		t.Fatal(err)
	}
	sum, err := Analyze(apps)
	if err != nil || sum.Count != 7 {
		t.Fatalf("example: %+v %v", sum, err)
	}
	raw, _ := json.Marshal(sum)
	if !strings.Contains(string(raw), `"items"`) {
		t.Fatal("summary JSON missing items")
	}
}

func TestSortedByPriority(t *testing.T) {
	sum, _ := Analyze(demoApplications)
	for i := 1; i < len(sum.Applications); i++ {
		if sum.Applications[i-1].Priority < sum.Applications[i].Priority {
			t.Fatal("not sorted")
		}
	}
}
