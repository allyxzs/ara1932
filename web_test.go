package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealthDemoPost(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		t.Fatal(err)
	}
	if health["agente"] != "ara1932" || health["porta"] != float64(19320) || health["ok"] != true {
		t.Fatalf("bad health: %v", health)
	}
	resp, err = http.Post(srv.URL+"/api/jam", "application/json",
		strings.NewReader(`{"fruit":"apple","fruit_g":2000,"sugar_ratio":0.6,"pectin":"none","jar_ml":500}`))
	if err != nil {
		t.Fatal(err)
	}
	var res JamResult
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatal(err)
	}
	if res.SugarG != 1200 || res.Jars < 2 {
		t.Fatalf("bad post result: %+v", res)
	}
}

func TestPageTrilingualAndReadmes(t *testing.T) {
	for _, frag := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"ara1932-lang", "localStorage"} {
		if !strings.Contains(pageHTML, frag) {
			t.Fatalf("page missing %s", frag)
		}
	}
	seg := strings.Split(strings.Split(pageHTML, "const I18N=")[1], ";\nlet lang")[0]
	for _, key := range []string{"title", "subtitle", "hero", "plan", "results", "run",
		"ok", "err", "limits", "warnings", "f_fruit", "f_sugar_ratio", "k_sugar_g", "k_jars"} {
		if got := strings.Count(seg, `"`+key+`":`); got != 3 {
			t.Fatalf("key %s appears %d times, want 3", key, got)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md",
			"assets/demo.gif", "assets/print.png", "assets/grafico.svg"} {
			if !strings.Contains(string(raw), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}
