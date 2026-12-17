package main

import (
	"math"
	"strings"
	"testing"
)

func TestDemoRoute(t *testing.T) {
	route, _, err := demoRoute()
	if err != nil {
		t.Fatal(err)
	}
	if len(route.Legs) != 7 {
		t.Fatalf("legs = %d, want 7", len(route.Legs))
	}
	if route.Legs[0].Stop.Name != "Oficina do Barro Vivo" {
		t.Fatalf("first stop = %q", route.Legs[0].Stop.Name)
	}
	if route.TotalKm <= 0 || route.TotalHours <= 0 {
		t.Fatalf("totals km=%v h=%v", route.TotalKm, route.TotalHours)
	}
	// cumulative distance is monotonic and ends at the total
	prev := 0.0
	for _, leg := range route.Legs {
		if leg.Cumulative < prev {
			t.Fatal("cumulative distance decreased")
		}
		prev = leg.Cumulative
	}
	if math.Abs(prev-route.TotalKm) > 1e-9 {
		t.Fatal("final cumulative != total")
	}
}

func TestNearestNeighbourOrder(t *testing.T) {
	in := RouteInput{Start: Point{0, 0}, SpeedKmh: 10, Stops: []Stop{
		{Name: "Far", X: 10, Y: 0, VisitMin: 10},
		{Name: "Near", X: 1, Y: 0, VisitMin: 10},
		{Name: "Mid", X: 3, Y: 0, VisitMin: 10},
	}}
	route := planRoute(in)
	got := []string{route.Legs[0].Stop.Name, route.Legs[1].Stop.Name, route.Legs[2].Stop.Name}
	if strings.Join(got, ",") != "Near,Mid,Far" {
		t.Fatalf("order = %v", got)
	}
	if math.Abs(route.TotalKm-10) > 1e-9 {
		t.Fatalf("total km = %v", route.TotalKm)
	}
}

func TestParseInputValidation(t *testing.T) {
	if _, err := parseInput([]byte(`{}`)); err == nil {
		t.Fatal("empty input accepted")
	}
	if _, err := parseInput([]byte(`{"stops":[{"name":""}]}`)); err == nil {
		t.Fatal("nameless stop accepted")
	}
	if _, err := parseInput([]byte(`not json`)); err == nil {
		t.Fatal("invalid JSON accepted")
	}
	in, err := parseInput([]byte(`{"stops":[{"name":"A","x_km":1,"y_km":1,"visit_min":5}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if in.SpeedKmh != 25 {
		t.Fatalf("default speed = %v", in.SpeedKmh)
	}
}

func TestGraficoDeterministic(t *testing.T) {
	route, _, _ := demoRoute()
	a := graficoSVG(route)
	if a != graficoSVG(route) {
		t.Fatal("chart not deterministic")
	}
	if !strings.HasPrefix(a, "<svg") || !strings.Contains(a, "#e8a33d") {
		t.Fatal("chart missing svg/accent")
	}
}

func TestReportLanguages(t *testing.T) {
	route, _, _ := demoRoute()
	if !strings.Contains(report(route, "pt", true), "Guia de Artesanato") {
		t.Fatal("pt header missing")
	}
	if !strings.Contains(report(route, "es", true), "Guía de Artesanía") {
		t.Fatal("es header missing")
	}
}
