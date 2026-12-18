package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const version = "1.0.0"

func printResult(res JamResult) {
	fmt.Printf("%s jam · %.0f g fruit · sugar %.0f g · yield %.0f g · %d jars · set %.1f C\n",
		res.Fruit, res.FruitG, res.SugarG, res.YieldG, res.Jars, res.SetTempC)
	for _, row := range res.Rows {
		fmt.Printf("%-28s %-14s %s\n", row.Label, row.Value, row.Note)
	}
	for _, w := range res.Warnings {
		fmt.Println("! " + w)
	}
}

func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1932 " + version)
	case "demo":
		fmt.Println("ARA 1932 — Preserves and Jam Planner (demo, 2026-12-18)")
		res, err := PlanJam(DemoRequest())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res)
	case "jam":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1932 jam exemplo/geleia.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req JamRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, "invalid JSON:", err)
			os.Exit(1)
		}
		res, err := PlanJam(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res)
	case "grafico":
		res, _ := PlanJam(DemoRequest())
		svg := GraficoSVG(res)
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("grafico written to " + args[1])
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1932 [demo|jam <file>|grafico [path]|serve|--version]")
		os.Exit(2)
	}
}
