package domain

import (
	"fmt"
	"math"
)

// EconInput is everything the pool-vs-co-load decision needs for one box.
// The load planner and the pools board both call Economics with these
// numbers, so they always agree.
type EconInput struct {
	BoxCost       float64 // all-in cost of the box, USD (freight, THC, CFS stuffing)
	SellPerWM     float64 // what shippers are charged per W/M (the lane's cost cap)
	HandlingPerWM float64 // Eimsky's handling cost per W/M
	ColoadRate    float64 // co-load partner's rate per W/M
	WM            float64 // chargeable W/M that would travel in the box
	FillPct       float64 // % of the box's usable space used, 0–100
	MinFillPct    float64 // own-box fill threshold, 0 = none
}

// Econ is the verdict: what an own box earns and saves, where it breaks even,
// and whether to pool (run the box) or co-load.
type Econ struct {
	CostPerWM      float64 // box cost per W/M carried; +Inf when empty
	Margin         float64 // WM × (sell − handling) − box cost, USD
	SavingVsCoload float64 // WM × co-load rate − box cost, USD (negative: co-load is cheaper)
	BreakEvenWM    float64 // W/M at which the box both covers its cost and beats co-load; +Inf if never
	Pool           bool    // run an own box (true) or co-load (false)
	Reason         string  // one line explaining the verdict
}

// Economics decides pool vs co-load for one box. An own box is recommended
// when it earns a positive margin at the selling price, costs no more than
// co-loading the same cargo, and is at least MinFillPct full.
func Economics(in EconInput) Econ {
	e := Econ{CostPerWM: math.Inf(1), BreakEvenWM: math.Inf(1)}
	if in.WM > 0 {
		e.CostPerWM = in.BoxCost / in.WM
	}
	unit := in.SellPerWM - in.HandlingPerWM
	e.Margin = Round(in.WM*unit-in.BoxCost, 0)
	e.SavingVsCoload = Round(in.WM*in.ColoadRate-in.BoxCost, 0)
	if unit > 0 && in.ColoadRate > 0 {
		e.BreakEvenWM = math.Max(in.BoxCost/unit, in.BoxCost/in.ColoadRate)
	} else if unit > 0 {
		e.BreakEvenWM = in.BoxCost / unit
	}
	switch {
	case in.WM <= 0:
		e.Reason = "Nothing to carry yet."
	case unit <= 0:
		e.Reason = "The selling price per W/M doesn't cover handling, so an own box can never break even."
	case e.Margin <= 0:
		e.Reason = fmt.Sprintf("Below break-even: loses USD %s at the selling price; needs %s W/M.", fmtInt(-e.Margin), fmtNum(e.BreakEvenWM))
	case e.SavingVsCoload < 0:
		e.Reason = fmt.Sprintf("Co-load is cheaper by USD %s for this cargo.", fmtInt(-e.SavingVsCoload))
	case in.MinFillPct > 0 && in.FillPct < in.MinFillPct:
		e.Reason = fmt.Sprintf("Only %s full, below the %s own-box threshold.", fmtPct(in.FillPct), fmtPct(in.MinFillPct))
	default:
		e.Pool = true
		e.Reason = fmt.Sprintf("Own box: margin USD %s, saves USD %s against co-load.", fmtInt(e.Margin), fmtInt(e.SavingVsCoload))
	}
	return e
}
