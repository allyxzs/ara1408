package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestBortleFromSQM(t *testing.T) {
	cases := []struct {
		sqm  float64
		want int
	}{{22.0, 1}, {21.95, 2}, {21.8, 3}, {21.4, 4}, {20.9, 5}, {20.0, 6}, {19.2, 7}, {18.6, 8}, {17.5, 9}}
	for _, c := range cases {
		if got := BortleFromSQM(c.sqm); got != c.want {
			t.Errorf("BortleFromSQM(%v) = %d, want %d", c.sqm, got, c.want)
		}
	}
}

func TestBortleFromNELM(t *testing.T) {
	if BortleFromNELM(7.8) != 1 || BortleFromNELM(6.4) != 4 || BortleFromNELM(3.5) != 9 {
		t.Fatal("NELM mapping wrong")
	}
}

func TestEstimateDemo(t *testing.T) {
	res, err := Estimate(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if res.Bortle != 4 || res.Score <= 0 || len(res.Checklist) < 5 {
		t.Fatalf("unexpected demo result: %+v", res)
	}
}

func TestEstimateMoonWorsens(t *testing.T) {
	in := DemoInput()
	in.MoonIllumination = 95
	res, err := Estimate(in)
	if err != nil {
		t.Fatal(err)
	}
	if res.EffectiveBortle != 6 {
		t.Fatalf("full moon should worsen effective class to 6, got %d", res.EffectiveBortle)
	}
}

func TestEstimateValidation(t *testing.T) {
	if _, err := Estimate(Input{Site: "x"}); err == nil {
		t.Fatal("expected error without sqm/nelm")
	}
	if _, err := Estimate(Input{SQM: 30}); err == nil {
		t.Fatal("expected error for sqm out of range")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	a, b := GraficoSVG(), GraficoSVG()
	if a != b || !strings.Contains(a, "Bortle 4") {
		t.Fatal("grafico not deterministic or missing content")
	}
}

func i18nKeys(t *testing.T, lang string) map[string]bool {
	t.Helper()
	re := regexp.MustCompile(`"` + lang + `":\s*\{([^}]*)\}`)
	m := re.FindStringSubmatch(paginaHTML)
	if m == nil {
		t.Fatalf("dictionary %s not found in page", lang)
	}
	keys := map[string]bool{}
	for _, km := range regexp.MustCompile(`"([A-Za-z_]+)":`).FindAllStringSubmatch(m[1], -1) {
		keys[km[1]] = true
	}
	return keys
}

func TestTrilingualPage(t *testing.T) {
	en, pt, es := i18nKeys(t, "en"), i18nKeys(t, "pt"), i18nKeys(t, "es")
	if len(en) < 15 {
		t.Fatalf("too few i18n keys: %d", len(en))
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Fatalf("key %s missing in pt/es", k)
		}
	}
	if len(pt) != len(en) || len(es) != len(en) {
		t.Fatal("i18n dictionaries have different key sets")
	}
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage"} {
		if !strings.Contains(paginaHTML, want) {
			t.Fatalf("page missing %s", want)
		}
	}
}

func TestReadmesLink(t *testing.T) {
	en, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
		if !strings.Contains(string(en), link) {
			t.Fatalf("README.md missing link %s", link)
		}
	}
	for _, f := range []string{"README.pt-BR.md", "README.es.md"} {
		if _, err := os.Stat(f); err != nil {
			t.Fatalf("missing %s", f)
		}
	}
}
