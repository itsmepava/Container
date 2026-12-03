package app

import (
	"context"
	"testing"
	"time"

	"github.com/itsmepava/container/internal/domain"
)

// TestShipmentMilestones: only the winning forwarder (or Eimsky staff) records
// post-B/L milestones, strictly in order, never in the future, and factories
// in the container are told.
func TestShipmentMilestones(t *testing.T) {
	a := testApp(t)
	ctx := context.Background()
	ops := userByEmail(t, a, "ops@eimsky.test")

	// An awarded tender from the seeded history, and its winner and a loser.
	var tid, cid, winnerCo int64
	if err := a.DB.QueryRow(ctx, `SELECT t.id, t.container_id, b.company_id FROM tenders t JOIN bids b ON b.id=t.awarded_bid_id
		WHERE t.status='awarded' ORDER BY t.id DESC LIMIT 1`).Scan(&tid, &cid, &winnerCo); err != nil {
		t.Fatal(err)
	}
	// The demo seed records milestones on past awards; start this one afresh.
	if _, err := a.DB.Exec(ctx, `DELETE FROM shipment_milestones WHERE container_id=$1`, cid); err != nil {
		t.Fatal(err)
	}
	if p, _ := a.ShipmentProgress(ctx, []int64{cid}); p[cid] == nil || p[cid].Done != 0 || p[cid].LatestLabel() == "" {
		t.Fatalf("progress of a fresh award: %+v", p[cid])
	}
	us, _ := a.UsersWhere(ctx, "u.company_id=$1", winnerCo)
	winner := us[0]
	others, _ := a.UsersWhere(ctx, "u.role='forwarder' AND u.company_id<>$1 AND u.company_id IS NOT NULL", winnerCo)
	loser := others[0]

	tl, err := a.TenderTimeline(ctx, winner, tid)
	if err != nil || tl == nil || len(tl.Steps) != 5 || tl.DoneCount != 0 || tl.Next().Kind != domain.MsCargoReceivedCFS {
		t.Fatalf("fresh timeline %+v %v", tl, err)
	}
	if _, err := a.TenderTimeline(ctx, loser, tid); err != ErrNotFound {
		t.Fatalf("losing forwarder saw the timeline: %v", err)
	}
	if _, err := a.RecordMilestone(ctx, loser, MilestoneInput{TenderID: tid, Kind: domain.MsCargoReceivedCFS}); err != ErrNotFound {
		t.Fatalf("losing forwarder recorded a milestone: %v", err)
	}
	if _, err := a.RecordMilestone(ctx, winner, MilestoneInput{TenderID: tid, Kind: domain.MsVesselDeparted}); err == nil {
		t.Fatal("skipped a milestone")
	}
	if _, err := a.RecordMilestone(ctx, winner, MilestoneInput{TenderID: tid, Kind: domain.MsCargoReceivedCFS, At: a.Now().Add(48 * time.Hour)}); err == nil {
		t.Fatal("future milestone accepted")
	}

	gateIn := a.Now().Add(-72 * time.Hour)
	tl, err = a.RecordMilestone(ctx, winner, MilestoneInput{TenderID: tid, Kind: domain.MsCargoReceivedCFS, At: gateIn, Reference: "GI-2291"})
	if err != nil || tl.DoneCount != 1 || tl.Steps[0].Reference != "GI-2291" || !tl.Steps[1].Next {
		t.Fatalf("gate-in: %+v %v", tl, err)
	}
	if _, err := a.RecordMilestone(ctx, winner, MilestoneInput{TenderID: tid, Kind: domain.MsCargoReceivedCFS}); err == nil {
		t.Fatal("recorded the same milestone twice")
	}
	if _, err := a.RecordMilestone(ctx, winner, MilestoneInput{TenderID: tid, Kind: domain.MsVesselDeparted, At: gateIn.Add(-time.Hour)}); err == nil {
		t.Fatal("milestone earlier than the previous one accepted")
	}
	if _, err := a.RecordMilestone(ctx, winner, MilestoneInput{TenderID: tid, Kind: domain.MsVesselDeparted, At: gateIn.Add(24 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	// Staff can record on the forwarder's behalf; the rest default to now.
	for _, k := range []domain.MilestoneKind{domain.MsArrivedColombo, domain.MsCustomsBOICleared} {
		if _, err := a.RecordMilestone(ctx, ops, MilestoneInput{TenderID: tid, Kind: k}); err != nil {
			t.Fatalf("%s: %v", k, err)
		}
	}
	tl, err = a.RecordMilestone(ctx, winner, MilestoneInput{TenderID: tid, Kind: domain.MsDestuffedReady, Note: "Bay 4"})
	if err != nil || !tl.Complete() || tl.Next() != nil || tl.Latest().Kind != domain.MsDestuffedReady {
		t.Fatalf("complete: %+v %v", tl, err)
	}

	// A factory in the container sees the same timeline and was notified.
	var bid, co int64
	if err := a.DB.QueryRow(ctx, `SELECT id, company_id FROM bookings WHERE container_id=$1 AND status='booked' LIMIT 1`, cid).Scan(&bid, &co); err != nil {
		t.Fatal(err)
	}
	ftl, _ := a.ContainerTimeline(ctx, cid)
	if ftl.DoneCount != 5 {
		t.Fatalf("factory timeline %d", ftl.DoneCount)
	}
	var n int
	_ = a.DB.QueryRow(ctx, `SELECT count(*) FROM notifications n JOIN users u ON u.id=n.user_id WHERE u.company_id=$1 AND n.title LIKE 'Ready for pickup%'`, co).Scan(&n)
	if n == 0 {
		t.Fatal("factory not told the cargo is ready")
	}

	// Containers without an award have no timeline.
	var open int64
	_ = a.DB.QueryRow(ctx, `SELECT id FROM containers WHERE status='planning' LIMIT 1`).Scan(&open)
	if tl, err := a.ContainerTimeline(ctx, open); err != nil || tl != nil {
		t.Fatalf("unawarded container timeline %+v %v", tl, err)
	}
}
