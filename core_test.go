package main

import (
	"os"
	"strings"
	"testing"
)

func TestLookupExactTrilingual(t *testing.T) {
	cases := []struct{ q, lang, cat string }{
		{"plastic bottle", "en", CatRecycle},
		{"garrafa pet", "pt", CatRecycle},
		{"botella de plástico", "es", CatRecycle},
		{"caixa de pizza", "pt", CatCompost},
		{"pilha", "pt", CatSpecial},
		{"aceite de cocina usado", "es", CatSpecial},
		{"camiseta", "pt", CatReuse},
		{"isopor", "pt", CatTrash},
		{"casca de ovo", "pt", CatCompost},
		{"lata de aerossol", "pt", CatSpecial},
	}
	for _, c := range cases {
		r := Lookup(c.q, c.lang)
		if !r.Found || r.Category != c.cat {
			t.Errorf("%q (%s): got %+v want category %s", c.q, c.lang, r, c.cat)
		}
		if r.Name == "" || r.Prep == "" || r.Caution == "" {
			t.Errorf("%q: empty localized fields %+v", c.q, r)
		}
	}
}

func TestLookupNormalizationAndContainment(t *testing.T) {
	if r := Lookup("  GARRAFA   PET!! ", "pt"); !r.Found || r.ID != "plastic-bottle" {
		t.Fatalf("case/punct: %+v", r)
	}
	if r := Lookup("onde jogo uma caixa de pizza engordurada", "pt"); !r.Found || r.ID != "pizza-box" {
		t.Fatalf("containment: %+v", r)
	}
	if r := Lookup("Óleo de Cozinha", "pt"); !r.Found || r.ID != "cooking-oil" {
		t.Fatalf("accents: %+v", r)
	}
}

func TestLookupUnknownGuidesToLocalRules(t *testing.T) {
	for _, lang := range []string{"en", "pt", "es"} {
		r := Lookup("mystery gadget xyz", lang)
		if r.Found || r.Category != CatUnknown || r.Prep == "" || r.Caution == "" {
			t.Fatalf("%s unknown: %+v", lang, r)
		}
	}
	if !strings.Contains(Lookup("zzz", "en").Prep, "local") &&
		!strings.Contains(Lookup("zzz", "en").Prep, "city") {
		t.Fatal("unknown guidance should mention local rules")
	}
	if r := Lookup("", "en"); r.Found {
		t.Fatal("empty query must not match")
	}
}

func TestCatalogCompleteTrilingual(t *testing.T) {
	if len(Catalog) < 20 {
		t.Fatalf("catalog too small: %d", len(Catalog))
	}
	seen := map[string]bool{}
	for _, it := range Catalog {
		if seen[it.ID] {
			t.Fatalf("duplicate id %s", it.ID)
		}
		seen[it.ID] = true
		for _, txt := range []LText{it.Name, it.Material, it.Prep, it.Caution} {
			if txt.EN == "" || txt.PT == "" || txt.ES == "" {
				t.Fatalf("%s missing translation: %+v", it.ID, txt)
			}
		}
		if len(it.Aliases) < 3 {
			t.Fatalf("%s needs EN/PT/ES aliases", it.ID)
		}
		ok := false
		for _, c := range Categories {
			if it.Category == c {
				ok = true
			}
		}
		if !ok {
			t.Fatalf("%s bad category %s", it.ID, it.Category)
		}
	}
	counts := CatalogCounts()
	for _, c := range Categories {
		if counts[c] == 0 {
			t.Fatalf("category %s empty", c)
		}
	}
}

func TestCheckDemo(t *testing.T) {
	s, err := Check(DemoItems(), "en")
	if err != nil || s.Total != 7 || s.Known != 6 {
		t.Fatalf("%+v %v", s, err)
	}
	if s.Counts[CatRecycle] != 1 || s.Counts[CatCompost] != 2 ||
		s.Counts[CatSpecial] != 2 || s.Counts[CatReuse] != 1 || s.Counts[CatUnknown] != 1 {
		t.Fatalf("counts %+v", s.Counts)
	}
	if _, err := Check(nil, "en"); err == nil {
		t.Fatal("empty list should fail")
	}
	if _, err := Check([]string{"  "}, "pt"); err == nil {
		t.Fatal("blank items should fail")
	}
	// localized names differ by language
	pt, _ := Check([]string{"plastic bottle"}, "pt")
	es, _ := Check([]string{"plastic bottle"}, "es")
	if pt.Results[0].Name == es.Results[0].Name {
		t.Fatal("pt/es names should differ")
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(), ChartSVG()
	if a != b || !strings.Contains(a, "ARA 1056") || !strings.Contains(a, "#ffb340") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1056-lang",
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`localStorage.getItem("ara1056-lang")||"en"`, "#ffb340"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	// same key set in the three dictionaries: each key appears 3 times as "key:\""
	keys := []string{"title", "subtitle", "where", "search", "placeholder", "prep",
		"caution", "bins", "catalog", "cataloghint", "batch", "batchhint", "checklist",
		"limits", "recycle", "special", "compost", "trash", "reuse", "unknown",
		"items", "known", "err", "material"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3 (en/pt/es)", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md",
			"assets/demo.gif", "assets/print.png", "assets/grafico.svg", "10560"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
