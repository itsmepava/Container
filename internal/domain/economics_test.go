package domain

import (
	"math"
	"strings"
	"testing"
)

func TestEconomics(t *testing.T) {
	base := EconInput{BoxCost: 2350, SellPerWM: 50, HandlingPerWM: 5, ColoadRate: 55, MinFillPct: 65}

	// A 40HC with 58 W/M at 90% full: margin 58×45−2350, saves 58×55−2350.
	in := base
	in.WM, in.FillPct = 58, 90
	e := Economics(in)
	if !e.Pool || e.Margin != 260 || e.SavingVsCoload != 840 || Round(e.CostPerWM, 2) != 40.52 {
		t.Fatalf("pool case %+v", e)
	}
	// Break-even is the stricter of covering cost at the selling price (52.2)
	// and beating co-load (42.7).
	if Round(e.BreakEvenWM, 1) != 52.2 {
		t.Fatalf("break-even %v", e.BreakEvenWM)
	}

	// Below break-even at the selling price: co-load.
	in.WM, in.FillPct = 40, 62
	if e := Economics(in); e.Pool || e.Margin >= 0 || !strings.Contains(e.Reason, "Below break-even") {
		t.Fatalf("below break-even %+v", e)
	}

	// Profitable at the selling price but co-load is cheaper (a generous
	// selling price with a cheap co-load partner).
	in = base
	in.SellPerWM, in.ColoadRate, in.WM, in.FillPct = 80, 30, 58, 90
	if e := Economics(in); e.Pool || e.Margin <= 0 || e.SavingVsCoload >= 0 || !strings.Contains(e.Reason, "Co-load is cheaper") {
		t.Fatalf("co-load cheaper %+v", e)
	}

	// Profitable and cheaper, but under the fill threshold.
	in = base
	in.BoxCost, in.WM, in.FillPct = 900, 30, 50
	if e := Economics(in); e.Pool || !strings.Contains(e.Reason, "threshold") {
		t.Fatalf("threshold %+v", e)
	}
	in.MinFillPct = 0
	if e := Economics(in); !e.Pool {
		t.Fatalf("no threshold %+v", e)
	}

	// Nothing booked: never pool, no division by zero.
	in = base
	if e := Economics(in); e.Pool || !math.IsInf(e.CostPerWM, 1) {
		t.Fatalf("empty %+v", e)
	}
	// Handling at or above the selling price: never breaks even.
	in = base
	in.HandlingPerWM, in.WM = 60, 58
	if e := Economics(in); e.Pool || !math.IsInf(e.BreakEvenWM, 1) || !strings.Contains(e.Reason, "never break even") {
		t.Fatalf("no unit margin %+v", e)
	}
}

// The planner's fleet options use the same verdict: an option that is
// profitable but dearer than co-load is never "Best".
func TestFleetUsesEconomics(t *testing.T) {
	opts := []FleetOption{{ID: 1, Spec: spec("40HC"), Grade: GradeA, Cost: 2350}}
	plans, best := PlanFleet(opts, 0.85, week49Lots(), EconRates{SellPerWM: 80, HandlingPerWM: 5, ColoadRate: 30})
	if best != -1 || plans[0].Status()[0] != "Co-load cheaper" || plans[0].Econ.Pool {
		t.Fatalf("best %d status %v", best, plans[0].Status())
	}
	plans, best = PlanFleet(opts, 0.85, week49Lots(), EconRates{SellPerWM: 50, HandlingPerWM: 5, ColoadRate: 55, MinFillPct: 65})
	if best != 0 || plans[0].Margin != plans[0].Econ.Margin || plans[0].BreakEven != plans[0].Econ.BreakEvenWM {
		t.Fatalf("pool %d %+v", best, plans[0].Econ)
	}
}
