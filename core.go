package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

const porta = 13560
const versao = "1.0.0"

const demoJSON = `{"start": {"x_km": 0, "y_km": 0}, "speed_kmh": 25, "stops": [{"name": "Oficina do Barro Vivo", "craft": "ceramics", "x_km": 2.0, "y_km": 1.0, "visit_min": 45, "story": 88}, {"name": "Casa das Rendeiras", "craft": "lace", "x_km": 5.5, "y_km": 3.0, "visit_min": 40, "story": 94}, {"name": "Atelie da Palha", "craft": "basketry", "x_km": 4.0, "y_km": 6.5, "visit_min": 35, "story": 76}, {"name": "Luteria do Rio", "craft": "luthiery", "x_km": 8.0, "y_km": 7.0, "visit_min": 50, "story": 91}, {"name": "Tecelagem da Serra", "craft": "weaving", "x_km": 10.5, "y_km": 4.5, "visit_min": 45, "story": 85}, {"name": "Pedra-Sabao do Alto", "craft": "stone carving", "x_km": 12.0, "y_km": 8.5, "visit_min": 30, "story": 72}, {"name": "Bonecas da Praca", "craft": "dollmaking", "x_km": 7.0, "y_km": 1.5, "visit_min": 25, "story": 68}]}`

type Point struct {
	X float64 `json:"x_km"`
	Y float64 `json:"y_km"`
}

type Stop struct {
	Name     string  `json:"name"`
	Craft    string  `json:"craft"`
	X        float64 `json:"x_km"`
	Y        float64 `json:"y_km"`
	VisitMin float64 `json:"visit_min"`
	Story    float64 `json:"story"`
}

type RouteInput struct {
	Start    Point   `json:"start"`
	SpeedKmh float64 `json:"speed_kmh"`
	Stops    []Stop  `json:"stops"`
}

type Leg struct {
	Stop       Stop
	LegKm      float64
	Cumulative float64
}

type Route struct {
	Legs       []Leg
	TotalKm    float64
	TravelMin  float64
	VisitMin   float64
	TotalHours float64
	SpeedKmh   float64
}

func parseInput(data []byte) (RouteInput, error) {
	var in RouteInput
	if err := json.Unmarshal(data, &in); err != nil {
		return in, fmt.Errorf("invalid JSON: %w", err)
	}
	if len(in.Stops) == 0 {
		return in, fmt.Errorf("stops must not be empty")
	}
	if in.SpeedKmh <= 0 {
		in.SpeedKmh = 25
	}
	for i, s := range in.Stops {
		if strings.TrimSpace(s.Name) == "" {
			return in, fmt.Errorf("stop %d needs a non-empty name", i+1)
		}
		if s.VisitMin < 0 {
			return in, fmt.Errorf("stop %q has negative visit_min", s.Name)
		}
	}
	return in, nil
}

func distance(ax, ay, bx, by float64) float64 {
	return math.Hypot(bx-ax, by-ay)
}

// planRoute orders stops by nearest neighbour from the start point.
// Ties break by higher story score, then name, for determinism.
func planRoute(in RouteInput) Route {
	remaining := make([]Stop, len(in.Stops))
	copy(remaining, in.Stops)
	route := Route{SpeedKmh: in.SpeedKmh}
	cx, cy := in.Start.X, in.Start.Y
	for len(remaining) > 0 {
		best := 0
		bestDist := distance(cx, cy, remaining[0].X, remaining[0].Y)
		for i := 1; i < len(remaining); i++ {
			d := distance(cx, cy, remaining[i].X, remaining[i].Y)
			if d < bestDist-1e-9 ||
				(math.Abs(d-bestDist) <= 1e-9 && (remaining[i].Story > remaining[best].Story ||
					(remaining[i].Story == remaining[best].Story && remaining[i].Name < remaining[best].Name))) {
				best, bestDist = i, d
			}
		}
		stop := remaining[best]
		remaining = append(remaining[:best], remaining[best+1:]...)
		route.TotalKm += bestDist
		route.VisitMin += stop.VisitMin
		route.Legs = append(route.Legs, Leg{Stop: stop, LegKm: bestDist, Cumulative: route.TotalKm})
		cx, cy = stop.X, stop.Y
	}
	route.TravelMin = route.TotalKm / route.SpeedKmh * 60
	route.TotalHours = (route.TravelMin + route.VisitMin) / 60
	return route
}

func noteKey(story float64) string {
	switch {
	case story >= 85:
		return "note_a"
	case story >= 70:
		return "note_b"
	default:
		return "note_c"
	}
}

type item struct {
	Title string `json:"title"`
	Meta  string `json:"meta"`
	Value string `json:"value"`
	Note  string `json:"note"`
}

func resultJSON(route Route, input json.RawMessage) ([]byte, error) {
	items := make([]item, 0, len(route.Legs))
	for _, leg := range route.Legs {
		items = append(items, item{
			Title: leg.Stop.Name,
			Meta:  fmt.Sprintf("%s · %.0f min visit · story %.0f", leg.Stop.Craft, leg.Stop.VisitMin, leg.Stop.Story),
			Value: fmt.Sprintf("%.1f", leg.Cumulative),
			Note:  noteKey(leg.Stop.Story),
		})
	}
	return json.Marshal(map[string]any{
		"ok": true, "agente": "ara1356",
		"metrics": []string{
			fmt.Sprintf("%d", len(route.Legs)),
			fmt.Sprintf("%.1f", route.TotalKm),
			fmt.Sprintf("%.1f", route.TotalHours),
		},
		"items": items,
		"input": input,
	})
}

func demoRoute() (Route, json.RawMessage, error) {
	in, err := parseInput([]byte(demoJSON))
	if err != nil {
		return Route{}, nil, err
	}
	return planRoute(in), json.RawMessage(demoJSON), nil
}

func report(route Route, lang string, demo bool) string {
	headers := map[string][2]string{
		"en": {"ARA 1356 — Craft Guide", "ARA 1356 — Craft Guide (demo, 2026-12-17)"},
		"pt": {"ARA 1356 — Guia de Artesanato", "ARA 1356 — Guia de Artesanato (demonstração, 2026-12-17)"},
		"es": {"ARA 1356 — Guía de Artesanía", "ARA 1356 — Guía de Artesanía (demostración, 2026-12-17)"},
	}
	h := headers[lang]
	if h[0] == "" {
		h = headers["en"]
	}
	var b strings.Builder
	if demo {
		b.WriteString(h[1] + "\n")
	} else {
		b.WriteString(h[0] + "\n")
	}
	for i, leg := range route.Legs {
		fmt.Fprintf(&b, "%d. %-24s %-14s +%4.1f km  (cum %5.1f km)  %.0f min  story %.0f\n",
			i+1, leg.Stop.Name, leg.Stop.Craft, leg.LegKm, leg.Cumulative, leg.Stop.VisitMin, leg.Stop.Story)
	}
	fmt.Fprintf(&b, "%d stops · %.1f km · %.0f min travel + %.0f min visits = %.1f h total\n",
		len(route.Legs), route.TotalKm, route.TravelMin, route.VisitMin, route.TotalHours)
	return b.String()
}
