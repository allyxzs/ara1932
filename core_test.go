package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDemoJam(t *testing.T) {
	res, err := PlanJam(DemoRequest())
	if err != nil {
		t.Fatal(err)
	}
	if res.SugarG != 650 || res.PectinG != 8 || res.Jars != 5 || res.SetTempC != 104.5 {
		t.Fatalf("unexpected demo: %+v", res)
	}
	if res.YieldG <= 1000 || res.YieldG >= 1680 {
		t.Fatalf("yield out of range: %.0f", res.YieldG)
	}
}

func TestExampleFileMatchesDemo(t *testing.T) {
	raw, err := os.ReadFile("exemplo/geleia.json")
	if err != nil {
		t.Fatal(err)
	}
	var req JamRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		t.Fatal(err)
	}
	res, err := PlanJam(req)
	if err != nil {
		t.Fatal(err)
	}
	demo, _ := PlanJam(DemoRequest())
	if res.YieldG != demo.YieldG || res.Jars != demo.Jars {
		t.Fatalf("example != demo: %+v vs %+v", res, demo)
	}
}

func TestLowSugarAndLowPectinWarnings(t *testing.T) {
	res, err := PlanJam(JamRequest{Fruit: "fig", FruitG: 1000, SugarRatio: 0.35, Pectin: "none", JarML: 250})
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(res.Warnings, " ")
	for _, frag := range []string{"low-sugar pectin", "low in natural pectin", "official canning guidance"} {
		if !strings.Contains(joined, frag) {
			t.Fatalf("missing warning %q in %q", frag, joined)
		}
	}
	// low-sugar pectin removes the low-sugar warning
	res2, _ := PlanJam(JamRequest{Fruit: "fig", FruitG: 1000, SugarRatio: 0.35, Pectin: "low-sugar", JarML: 250})
	if strings.Contains(strings.Join(res2.Warnings, " "), "weak set") {
		t.Fatal("low-sugar pectin should clear the weak-set warning")
	}
}

func TestInvalidInputs(t *testing.T) {
	for _, req := range []JamRequest{
		{Fruit: "nope", FruitG: 1000, SugarRatio: 0.65, Pectin: "regular", JarML: 250},
		{Fruit: "apple", FruitG: 100, SugarRatio: 0.65, Pectin: "regular", JarML: 250},
		{Fruit: "apple", FruitG: 1000, SugarRatio: 0.1, Pectin: "regular", JarML: 250},
		{Fruit: "apple", FruitG: 1000, SugarRatio: 0.65, Pectin: "nope", JarML: 250},
		{Fruit: "apple", FruitG: 1000, SugarRatio: 0.65, Pectin: "regular", JarML: 50},
	} {
		if _, err := PlanJam(req); err == nil {
			t.Fatalf("expected error for %+v", req)
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	res, _ := PlanJam(DemoRequest())
	if GraficoSVG(res) != GraficoSVG(res) {
		t.Fatal("grafico not deterministic")
	}
}
