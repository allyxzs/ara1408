package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const version = "1.0.0"

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func main() {
	args := os.Args[1:]
	lang := "en"
	filtered := args[:0]
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			i++
			continue
		}
		filtered = append(filtered, args[i])
	}
	if lang != "en" && lang != "pt" && lang != "es" {
		fmt.Fprintln(os.Stderr, "invalid --lang, use en|pt|es")
		os.Exit(2)
	}
	args = filtered
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1408", version)
	case "demo":
		res, err := Estimate(DemoInput())
		if err != nil {
			fatal(err)
		}
		printJSON(res)
	case "estimate":
		if len(args) < 2 {
			fatal(fmt.Errorf("usage: ara1408 estimate exemplo/site.json"))
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fatal(err)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fatal(err)
		}
		res, err := Estimate(in)
		if err != nil {
			fatal(err)
		}
		printJSON(res)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(GraficoSVG()), 0o644); err != nil {
			fatal(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fatal(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | estimate <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
