package main

import (
	"fmt"
	"math"
	"strings"
)

// Input is one observing-site reading.
type Input struct {
	Site             string  `json:"site"`
	SQM              float64 `json:"sqm"`              // sky brightness, mag/arcsec^2 (0 = unknown)
	NELM             float64 `json:"nelm"`             // naked-eye limiting magnitude (0 = unknown)
	MoonIllumination float64 `json:"moonIllumination"` // percent 0..100
	AltitudeM        float64 `json:"altitudeM"`
}

// Result is the Bortle estimate plus a trip checklist.
type Result struct {
	Site            string   `json:"site"`
	Bortle          int      `json:"bortle"`
	BortleLabel     string   `json:"bortleLabel"`
	Basis           string   `json:"basis"`
	Score           float64  `json:"score"`
	MilkyWay        string   `json:"milkyWay"`
	ExpectedNELM    float64  `json:"expectedNelm"`
	EffectiveBortle int      `json:"effectiveBortleTonight"`
	Checklist       []string `json:"checklist"`
	Notes           []string `json:"notes"`
}

var bortleLabels = []string{"", "Excellent dark-sky site", "Typical truly dark site",
	"Rural sky", "Rural/suburban transition", "Suburban sky", "Bright suburban sky",
	"Suburban/urban transition", "City sky", "Inner-city sky"}

// sqmThresholds: minimum SQM for classes 1..8 (class 9 below the last).
var sqmThresholds = []float64{21.99, 21.89, 21.69, 21.25, 20.49, 19.50, 18.94, 18.38}
var nelmThresholds = []float64{7.6, 7.1, 6.6, 6.1, 5.6, 5.1, 4.6, 4.1}

func classFrom(value float64, thresholds []float64) int {
	for i, t := range thresholds {
		if value >= t {
			return i + 1
		}
	}
	return 9
}

// BortleFromSQM converts sky brightness (mag/arcsec^2) to a Bortle class.
func BortleFromSQM(sqm float64) int { return classFrom(sqm, sqmThresholds) }

// BortleFromNELM converts naked-eye limiting magnitude to a Bortle class.
func BortleFromNELM(nelm float64) int { return classFrom(nelm, nelmThresholds) }

func expectedNELM(bortle int) float64 {
	table := []float64{0, 7.8, 7.3, 6.8, 6.3, 5.8, 5.3, 4.8, 4.3, 3.8}
	if bortle < 1 || bortle > 9 {
		return 0
	}
	return table[bortle]
}

func milkyWay(bortle int) string {
	switch {
	case bortle <= 2:
		return "Milky Way casts a faint shadow; structure and dark lanes are obvious"
	case bortle <= 4:
		return "Milky Way clearly visible with structure, especially overhead"
	case bortle == 5:
		return "Milky Way faint and washed out, best near the zenith"
	case bortle == 6:
		return "Milky Way only hinted near the zenith on the best nights"
	default:
		return "Milky Way not visible; focus on Moon, planets and bright doubles"
	}
}

// Estimate validates the input and builds the result.
func Estimate(in Input) (Result, error) {
	if strings.TrimSpace(in.Site) == "" {
		in.Site = "Unnamed site"
	}
	if in.SQM == 0 && in.NELM == 0 {
		return Result{}, fmt.Errorf("provide sqm (mag/arcsec^2) or nelm (limiting magnitude)")
	}
	if in.SQM < 0 || in.SQM > 23 {
		return Result{}, fmt.Errorf("sqm out of range 0..23: %v", in.SQM)
	}
	if in.NELM < 0 || in.NELM > 9 {
		return Result{}, fmt.Errorf("nelm out of range 0..9: %v", in.NELM)
	}
	if in.MoonIllumination < 0 || in.MoonIllumination > 100 {
		return Result{}, fmt.Errorf("moonIllumination out of range 0..100: %v", in.MoonIllumination)
	}
	bortle, basis := 0, ""
	if in.SQM > 0 {
		bortle, basis = BortleFromSQM(in.SQM), fmt.Sprintf("SQM %.2f mag/arcsec^2", in.SQM)
		if in.NELM > 0 {
			basis += fmt.Sprintf(" (NELM %.1f suggests class %d)", in.NELM, BortleFromNELM(in.NELM))
		}
	} else {
		bortle, basis = BortleFromNELM(in.NELM), fmt.Sprintf("NELM %.1f", in.NELM)
	}
	effective := bortle
	if in.MoonIllumination >= 70 {
		effective += 2
	} else if in.MoonIllumination >= 40 {
		effective++
	}
	if effective > 9 {
		effective = 9
	}
	score := float64(10-bortle) * 10
	score -= in.MoonIllumination * 0.15
	if in.AltitudeM >= 1500 {
		score += 5
	} else if in.AltitudeM >= 800 {
		score += 2
	}
	score = math.Max(0, math.Min(100, math.Round(score*10)/10))

	checklist := []string{"Arrive before astronomical dusk and let your eyes adapt 30 minutes",
		"Red torch only; dim phone screens and car lights",
		"Check cloud cover, humidity and wind for the exact hours"}
	if bortle >= 6 {
		checklist = append(checklist, "Pick targets high overhead, away from the light dome",
			"Consider a light-pollution filter for nebulae, or drive 30+ minutes darker")
	} else {
		checklist = append(checklist, "Plan Milky Way core timing and a wide-field photo",
			"Bring binoculars: dark skies reward sweeping the galactic plane")
	}
	if in.MoonIllumination >= 40 {
		checklist = append(checklist, "Moon is bright: schedule deep-sky for after moonset or pick another night")
	} else {
		checklist = append(checklist, "Moon is kind tonight: deep-sky targets are on")
	}
	if in.AltitudeM >= 1000 {
		checklist = append(checklist, "Altitude helps transparency but nights get cold: layers, hat, warm drink")
	}
	checklist = append(checklist, "Tell someone where you are; check local access rules and leave no trace")

	notes := []string{fmt.Sprintf("Bortle %d = %s", bortle, bortleLabels[bortle]),
		"Bortle is a subjective visual scale; thresholds here are published approximations"}
	if effective != bortle {
		notes = append(notes, fmt.Sprintf("Moonlight tonight makes it feel like class %d", effective))
	}
	return Result{Site: in.Site, Bortle: bortle, BortleLabel: bortleLabels[bortle], Basis: basis,
		Score: score, MilkyWay: milkyWay(bortle), ExpectedNELM: expectedNELM(bortle),
		EffectiveBortle: effective, Checklist: checklist, Notes: notes}, nil
}

// DemoInput is the fixed, deterministic demo site.
func DemoInput() Input {
	return Input{Site: "Serra do Cipó lookout", SQM: 21.4, NELM: 6.4, MoonIllumination: 18, AltitudeM: 1250}
}

// DemoSites feeds the chart with fixed fictional readings.
func DemoSites() []Input {
	return []Input{
		{Site: "City rooftop", SQM: 18.1, MoonIllumination: 18, AltitudeM: 760},
		{Site: "Suburb park", SQM: 19.8, MoonIllumination: 18, AltitudeM: 800},
		{Site: "Small town edge", SQM: 20.9, MoonIllumination: 18, AltitudeM: 900},
		{Site: "Serra do Cipó lookout", SQM: 21.4, MoonIllumination: 18, AltitudeM: 1250},
		{Site: "High desert", SQM: 21.95, MoonIllumination: 18, AltitudeM: 2400},
	}
}
