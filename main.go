package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	raw := os.Args[1:]
	lang := "en"
	var args []string
	for i := 0; i < len(raw); i++ {
		if raw[i] == "--lang" && i+1 < len(raw) {
			lang = raw[i+1]
			i++
		} else {
			args = append(args, raw[i])
		}
	}
	if lang != "en" && lang != "pt" && lang != "es" {
		fmt.Fprintln(os.Stderr, "--lang must be en, pt or es")
		os.Exit(1)
	}
	cmd := "help"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "-V", "version":
		fmt.Println("ara1356 " + versao)
	case "demo":
		route, _, err := demoRoute()
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		fmt.Print(report(route, lang, true))
	case "route":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1356 route <file.json>")
			os.Exit(1)
		}
		data, err := os.ReadFile(args[1])
		if err == nil {
			var in RouteInput
			in, err = parseInput(data)
			if err == nil {
				fmt.Print(report(planRoute(in), lang, false))
				_ = json.RawMessage(data)
				return
			}
		}
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	case "grafico":
		route, _, err := demoRoute()
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		svg := graficoSVG(route)
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
			fmt.Println("wrote " + args[1])
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	default:
		fmt.Println("ARA 1356 — Craft Guide\n\nUsage:\n  ara1356 demo [--lang en|pt|es]\n  ara1356 route <file.json>\n  ara1356 grafico [output.svg]\n  ara1356 serve        # http://127.0.0.1:13560\n  ara1356 --version")
	}
}
