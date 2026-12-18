package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const version = "1.0.0"

func load(path string) ([]Application, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Applications []Application `json:"applications"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	return payload.Applications, nil
}

func run(args []string) int {
	lang := "en"
	filtered := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" {
			if i+1 >= len(args) || (args[i+1] != "en" && args[i+1] != "pt" && args[i+1] != "es") {
				fmt.Fprintln(os.Stderr, "usage: --lang en|pt|es")
				return 2
			}
			lang = args[i+1]
			i++
			continue
		}
		filtered = append(filtered, args[i])
	}
	if len(filtered) == 0 {
		fmt.Println("usage: ara2088 demo|atlas <file.json>|grafico [out.svg]|serve [--lang en|pt|es]")
		return 0
	}
	fail := func(err error) int {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	switch filtered[0] {
	case "--version":
		fmt.Println("ara2088", version)
	case "--help", "-h":
		fmt.Println("usage: ara2088 demo|atlas <file.json>|grafico [out.svg]|serve [--lang en|pt|es]")
	case "demo":
		sum, err := Analyze(demoApplications)
		if err != nil {
			return fail(err)
		}
		fmt.Println(report(sum, lang, true))
	case "atlas":
		if len(filtered) < 2 {
			return fail(fmt.Errorf("missing file"))
		}
		apps, err := load(filtered[1])
		if err != nil {
			return fail(err)
		}
		sum, err := Analyze(apps)
		if err != nil {
			return fail(err)
		}
		fmt.Println(report(sum, lang, false))
	case "grafico":
		out := "assets/grafico.svg"
		if len(filtered) > 1 {
			out = filtered[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(demoApplications)), 0o644); err != nil {
			return fail(err)
		}
		fmt.Println(out)
	case "serve":
		if err := serve(); err != nil {
			return fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", filtered[0])
		return 2
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:])) }
