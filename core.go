package main

import (
	"fmt"
	"math"
)

// Fruit natural pectin level and typical acidity note.
var fruits = map[string]struct {
	Pectin string // low, medium, high
	Acid   string
}{
	"strawberry": {"low", "low acid: lemon juice helps the set"},
	"apple":      {"high", "pectin-rich: sets even without added pectin"},
	"orange":     {"high", "peel and pith carry the pectin (marmalade)"},
	"plum":       {"medium", "skins add pectin and color"},
	"fig":        {"low", "low acid and low pectin: lemon + pectin advised"},
	"pineapple":  {"low", "fresh pineapple enzymes fight gelatin, not pectin"},
}

type JamRequest struct {
	Fruit      string  `json:"fruit"`
	FruitG     float64 `json:"fruit_g"`
	SugarRatio float64 `json:"sugar_ratio"`
	Pectin     string  `json:"pectin"`
	JarML      float64 `json:"jar_ml"`
}

type Row struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Note  string `json:"note"`
}

type JamResult struct {
	Fruit       string   `json:"fruit"`
	FruitG      float64  `json:"fruit_g"`
	SugarG      float64  `json:"sugar_g"`
	PectinG     float64  `json:"pectin_g"`
	LemonML     float64  `json:"lemon_ml"`
	YieldG      float64  `json:"yield_g"`
	Jars        int      `json:"jars"`
	SetTempC    float64  `json:"set_temp_c"`
	CookMin     int      `json:"cook_min"`
	Rows        []Row    `json:"rows"`
	Warnings    []string `json:"warnings"`
	Chart       [][]any  `json:"chart"`
}

func PlanJam(req JamRequest) (JamResult, error) {
	fruit, ok := fruits[req.Fruit]
	if !ok {
		return JamResult{}, fmt.Errorf("unknown fruit: %s", req.Fruit)
	}
	if req.FruitG < 200 || req.FruitG > 10000 {
		return JamResult{}, fmt.Errorf("fruit_g must be between 200 and 10000")
	}
	if req.SugarRatio < 0.2 || req.SugarRatio > 1.0 {
		return JamResult{}, fmt.Errorf("sugar_ratio must be between 0.2 and 1.0")
	}
	if req.JarML < 100 || req.JarML > 1000 {
		return JamResult{}, fmt.Errorf("jar_ml must be between 100 and 1000")
	}
	var pectinPerKg float64
	switch req.Pectin {
	case "none":
		pectinPerKg = 0
	case "regular":
		pectinPerKg = 8
	case "low-sugar":
		pectinPerKg = 10
	default:
		return JamResult{}, fmt.Errorf("unknown pectin: %s", req.Pectin)
	}

	sugarG := req.FruitG * req.SugarRatio
	pectinG := pectinPerKg * req.FruitG / 1000
	lemonML := 30 * req.FruitG / 1000
	// Cooked yield: fruit + sugar + lemon, minus ~18% evaporation to gel point.
	yieldG := (req.FruitG + sugarG + lemonML) * 0.82
	// Jam density ~1.25 g/ml; fill jars to 90% leaving headspace.
	jars := int(math.Ceil(yieldG / 1.25 / (req.JarML * 0.9)))
	cookMin := int(math.Round(18 + req.FruitG/1000*7))
	if req.Pectin != "none" {
		cookMin = int(math.Round(float64(cookMin) * 0.7))
	}

	warnings := []string{}
	if req.SugarRatio < 0.5 && req.Pectin != "low-sugar" {
		warnings = append(warnings, "Sugar below 0.5 without low-sugar pectin: weak set and shorter safe storage; refrigerate.")
	}
	if fruit.Pectin == "low" && req.Pectin == "none" {
		warnings = append(warnings, req.Fruit+" is low in natural pectin: expect a soft, spoonable set without added pectin.")
	}
	if req.SugarRatio >= 0.85 {
		warnings = append(warnings, "Very sweet ratio: firm set, but fruit flavor steps back.")
	}
	warnings = append(warnings, "Planning estimate only: use a tested recipe and official canning guidance for shelf-stable jars; when in doubt refrigerate or freeze.")

	rows := []Row{
		{"Fruit · " + req.Fruit, fmt.Sprintf("%.0f g", req.FruitG), "natural pectin: " + fruit.Pectin + " · " + fruit.Acid},
		{"Sugar", fmt.Sprintf("%.0f g", sugarG), fmt.Sprintf("ratio %.2f of fruit weight", req.SugarRatio)},
		{"Added pectin · " + req.Pectin, fmt.Sprintf("%.0f g", pectinG), "mix with part of the sugar to avoid clumps"},
		{"Lemon juice", fmt.Sprintf("%.0f ml", lemonML), "acidity for set and brightness"},
		{"Cooked yield", fmt.Sprintf("%.0f g", yieldG), "after ~18% evaporation"},
		{"Jars to sterilize", fmt.Sprintf("%d × %.0f ml", jars, req.JarML), "fill to 90%, 6 mm headspace"},
		{"Gel set point", "104.5 °C", "or a wrinkle on a frozen plate"},
		{"Cook time estimate", fmt.Sprintf("%d min", cookMin), "rolling boil, stir to prevent scorching"},
	}
	return JamResult{
		Fruit: req.Fruit, FruitG: req.FruitG, SugarG: math.Round(sugarG),
		PectinG: math.Round(pectinG), LemonML: math.Round(lemonML),
		YieldG: math.Round(yieldG), Jars: jars, SetTempC: 104.5, CookMin: cookMin,
		Rows: rows, Warnings: warnings,
		Chart: [][]any{
			{"fruit", math.Round(req.FruitG), "#4ade80"},
			{"sugar", math.Round(sugarG), "#facc15"},
			{"yield", math.Round(yieldG), "#fb923c"},
		},
	}, nil
}

func DemoRequest() JamRequest {
	return JamRequest{Fruit: "strawberry", FruitG: 1000, SugarRatio: 0.65, Pectin: "regular", JarML: 250}
}
