package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

var catLabels = map[string]map[string]string{
	"en": {"recycle": "RECYCLE", "special": "SPECIAL DROP-OFF", "compost": "COMPOST", "trash": "TRASH", "reuse": "REUSE / DONATE", "unknown": "UNKNOWN — CHECK LOCAL RULES"},
	"pt": {"recycle": "RECICLAR", "special": "COLETA ESPECIAL", "compost": "COMPOSTAR", "trash": "LIXO COMUM", "reuse": "REUTILIZAR / DOAR", "unknown": "DESCONHECIDO — CONFIRA A REGRA LOCAL"},
	"es": {"recycle": "RECICLAR", "special": "PUNTO ESPECIAL", "compost": "COMPOSTAR", "trash": "BASURA COMÚN", "reuse": "REUTILIZAR / DONAR", "unknown": "DESCONOCIDO — REVISA LA NORMA LOCAL"},
}

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1056 — Recycling Guide (demo, 2026-12-17)",
		"pt": "ARA 1056 — Guia de Reciclagem (demo, 2026-12-17)",
		"es": "ARA 1056 — Guía de Reciclaje (demo, 2026-12-17)",
	}
	prep := map[string]string{"en": "prep", "pt": "preparo", "es": "preparación"}
	fmt.Println(titles[lang])
	for _, r := range s.Results {
		fmt.Printf("- %-24s -> %-34s %s\n", r.Query, catLabels[lang][r.Category], r.Name)
		fmt.Printf("    %s: %s\n", prep[lang], r.Prep)
	}
	parts := []string{}
	for _, c := range SortedCategories(s.Counts) {
		parts = append(parts, fmt.Sprintf("%s %d", c, s.Counts[c]))
	}
	foot := map[string]string{
		"en": "%d items · %d known · %s · catalog of %d items. Local rules vary — this guide does not replace your city or collection service.\n",
		"pt": "%d itens · %d conhecidos · %s · catálogo de %d itens. As regras locais variam — este guia não substitui sua cidade ou serviço de coleta.\n",
		"es": "%d artículos · %d conocidos · %s · catálogo de %d artículos. Las normas locales varían: esta guía no sustituye a tu ciudad ni al servicio de recogida.\n",
	}
	fmt.Printf(foot[lang], s.Total, s.Known, strings.Join(parts, " · "), s.CatalogN)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			return normLang(args[i+1])
		}
		if strings.HasPrefix(a, "--lang=") {
			return normLang(strings.TrimPrefix(a, "--lang="))
		}
	}
	return "en"
}

// positional returns args without --lang flags.
func positional(args []string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" {
			i++
			continue
		}
		if strings.HasPrefix(args[i], "--lang=") {
			continue
		}
		out = append(out, args[i])
	}
	return out
}

type checkRequest struct {
	Items []string `json:"items"`
	Item  string   `json:"item"`
	Lang  string   `json:"lang"`
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	pos := positional(args)
	cmd := "demo"
	if len(pos) > 0 {
		cmd = pos[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1056 1.0.0")
	case "demo":
		s, err := Check(DemoItems(), lang)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "where", "onde", "donde":
		if len(pos) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1056 where \"pizza box\" [--lang en|pt|es]")
			os.Exit(2)
		}
		s, err := Check([]string{strings.Join(pos[1:], " ")}, lang)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "check", "consultar", "revisar":
		if len(pos) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1056 check exemplo/items.json [--lang en|pt|es]")
			os.Exit(2)
		}
		raw, err := os.ReadFile(pos[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req checkRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		items := req.Items
		if req.Item != "" {
			items = append(items, req.Item)
		}
		if req.Lang != "" && lang == "en" {
			lang = normLang(req.Lang)
		}
		s, err := Check(items, lang)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(pos) > 1 {
			out = pos[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | where \"<item>\" | check <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
