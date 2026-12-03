package domain

// MilestoneKind is a post-B/L import step for an awarded container.
type MilestoneKind string

const (
	MsCargoReceivedCFS  MilestoneKind = "cargo_received_cfs"
	MsVesselDeparted    MilestoneKind = "vessel_departed"
	MsArrivedColombo    MilestoneKind = "arrived_colombo"
	MsCustomsBOICleared MilestoneKind = "customs_boi_cleared"
	MsDestuffedReady    MilestoneKind = "destuffed_ready"
)

// Milestones lists the steps in the order they must happen.
var Milestones = []MilestoneKind{MsCargoReceivedCFS, MsVesselDeparted, MsArrivedColombo, MsCustomsBOICleared, MsDestuffedReady}

// Seq is the step's 1-based position, or 0 if unknown.
func (k MilestoneKind) Seq() int {
	for i, m := range Milestones {
		if m == k {
			return i + 1
		}
	}
	return 0
}

func (k MilestoneKind) Valid() bool { return k.Seq() > 0 }

// Label is the step's name as people say it.
func (k MilestoneKind) Label() string {
	switch k {
	case MsCargoReceivedCFS:
		return "Cargo received at origin CFS"
	case MsVesselDeparted:
		return "Vessel departed"
	case MsArrivedColombo:
		return "Arrived at Port of Colombo"
	case MsCustomsBOICleared:
		return "Customs / BOI cleared"
	case MsDestuffedReady:
		return "De-stuffed, ready for pickup"
	}
	return string(k)
}

// Short is a compact label for timelines and buttons.
func (k MilestoneKind) Short() string {
	switch k {
	case MsCargoReceivedCFS:
		return "CFS gate-in"
	case MsVesselDeparted:
		return "Departed (ATD)"
	case MsArrivedColombo:
		return "Arrived Colombo (ATA)"
	case MsCustomsBOICleared:
		return "CUSDEC / BOI cleared"
	case MsDestuffedReady:
		return "Ready for pickup"
	}
	return string(k)
}

// Help says what the step means and which reference to record.
func (k MilestoneKind) Help() string {
	switch k {
	case MsCargoReceivedCFS:
		return "All lots gated in at the origin CFS. Reference: gate-in or receipt number."
	case MsVesselDeparted:
		return "Actual time of departure. Reference: B/L number."
	case MsArrivedColombo:
		return "Actual time of arrival at the Port of Colombo."
	case MsCustomsBOICleared:
		return "CUSDEC lodged and released, or BOI approval granted. Reference: CUSDEC or BOI number."
	case MsDestuffedReady:
		return "De-stuffed at the Colombo CFS; factories can collect."
	}
	return ""
}

// NextMilestone is the first step not yet reached, or "" when all are done.
func NextMilestone(done map[MilestoneKind]bool) MilestoneKind {
	for _, m := range Milestones {
		if !done[m] {
			return m
		}
	}
	return ""
}
