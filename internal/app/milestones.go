package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/itsmepava/container/internal/domain"
)

// Milestone is one step of an awarded container's import timeline.
type Milestone struct {
	Kind      domain.MilestoneKind
	Seq       int
	Label     string
	Short     string
	Help      string
	Done      bool
	Next      bool // the step to record now
	At        *time.Time
	Reference string
	Note      string
	By        string
}

// Timeline is a container's milestones, all five in order, with progress.
type Timeline struct {
	TenderID    int64
	ContainerID int64
	Steps       []Milestone
	DoneCount   int
}

// Next is the step to record now, or nil when the shipment is complete.
func (t *Timeline) Next() *Milestone {
	for i := range t.Steps {
		if t.Steps[i].Next {
			return &t.Steps[i]
		}
	}
	return nil
}

func (t *Timeline) Complete() bool { return t.DoneCount == len(t.Steps) }

// Latest is the most recent step reached, or nil.
func (t *Timeline) Latest() *Milestone {
	var last *Milestone
	for i := range t.Steps {
		if t.Steps[i].Done {
			last = &t.Steps[i]
		}
	}
	return last
}

// awardedTender is the awarded tender on a container and its winning forwarder (0 for a co-load award).
func (a *App) awardedTender(ctx context.Context, q Querier, containerID int64) (tenderID, winner int64, err error) {
	err = q.QueryRow(ctx, `SELECT t.id, COALESCE(b.company_id,0) FROM tenders t LEFT JOIN bids b ON b.id=t.awarded_bid_id
		WHERE t.container_id=$1 AND t.status='awarded'`, containerID).Scan(&tenderID, &winner)
	return
}

// ContainerTimeline returns the import timeline of an awarded container, or
// nil when the container has no awarded tender yet.
func (a *App) ContainerTimeline(ctx context.Context, containerID int64) (*Timeline, error) {
	if containerID == 0 {
		return nil, nil
	}
	tid, _, err := a.awardedTender(ctx, a.DB, containerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	t := &Timeline{TenderID: tid, ContainerID: containerID}
	rows, err := a.DB.Query(ctx, `SELECT m.kind, m.occurred_at, m.reference, m.note, COALESCE(u.name,'')
		FROM shipment_milestones m LEFT JOIN users u ON u.id=m.recorded_by WHERE m.container_id=$1`, containerID)
	if err != nil {
		return nil, err
	}
	got := map[domain.MilestoneKind]Milestone{}
	for rows.Next() {
		var m Milestone
		var k string
		var at time.Time
		if err := rows.Scan(&k, &at, &m.Reference, &m.Note, &m.By); err != nil {
			rows.Close()
			return nil, err
		}
		m.At = &at
		got[domain.MilestoneKind(k)] = m
	}
	rows.Close()
	done := map[domain.MilestoneKind]bool{}
	for k := range got {
		done[k] = true
	}
	next := domain.NextMilestone(done)
	for _, k := range domain.Milestones {
		m := got[k]
		m.Kind, m.Seq, m.Label, m.Short, m.Help = k, k.Seq(), k.Label(), k.Short(), k.Help()
		m.Done, m.Next = done[k], k == next
		if m.Done {
			t.DoneCount++
		}
		t.Steps = append(t.Steps, m)
	}
	return t, nil
}

// TenderTimeline is ContainerTimeline for a tender, checked for the user:
// the winning forwarder, or Eimsky staff.
func (a *App) TenderTimeline(ctx context.Context, u *User, tenderID int64) (*Timeline, error) {
	var cid int64
	if err := a.DB.QueryRow(ctx, `SELECT container_id FROM tenders WHERE id=$1`, tenderID).Scan(&cid); err != nil {
		return nil, notFound(err)
	}
	if !u.IsStaff() {
		_, winner, err := a.awardedTender(ctx, a.DB, cid)
		if err != nil || winner == 0 || winner != u.CompanyID {
			return nil, ErrNotFound
		}
	}
	return a.ContainerTimeline(ctx, cid)
}

// MilestoneInput is one step being recorded.
type MilestoneInput struct {
	TenderID  int64
	Kind      domain.MilestoneKind
	At        time.Time // when it happened; zero = now
	Reference string
	Note      string
}

// RecordMilestone records the next import step for an awarded container.
// Steps go strictly in order, each no earlier than the one before and not in
// the future. The winning forwarder records them; Eimsky staff may record one
// on the forwarder's behalf. The container's factories are told.
func (a *App) RecordMilestone(ctx context.Context, actor *User, in MilestoneInput) (*Timeline, error) {
	if !in.Kind.Valid() {
		return nil, Errf("Choose a milestone.")
	}
	in.Reference, in.Note = strings.TrimSpace(in.Reference), strings.TrimSpace(in.Note)
	if len(in.Reference) > 80 || len(in.Note) > 500 {
		return nil, Errf("Keep the reference under 80 characters and the note under 500.")
	}
	now := a.Now()
	if in.At.IsZero() {
		in.At = now
	}
	if in.At.After(now.Add(10 * time.Minute)) {
		return nil, Errf("A milestone can't be in the future.")
	}
	var cid int64
	var tref string
	err := a.Tx(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT container_id, ref FROM tenders WHERE id=$1 FOR UPDATE`, in.TenderID).Scan(&cid, &tref); err != nil {
			return notFound(err)
		}
		_, winner, err := a.awardedTender(ctx, tx, cid)
		if errors.Is(err, pgx.ErrNoRows) {
			return Errf("Milestones start once the container is awarded.")
		}
		if err != nil {
			return err
		}
		if !actor.IsStaff() && (winner == 0 || actor.CompanyID != winner) {
			return ErrNotFound
		}
		var lastSeq int
		var lastAt *time.Time
		if err := tx.QueryRow(ctx, `SELECT COALESCE(max(seq),0), max(occurred_at) FROM shipment_milestones WHERE container_id=$1`, cid).Scan(&lastSeq, &lastAt); err != nil {
			return err
		}
		if in.Kind.Seq() != lastSeq+1 {
			if in.Kind.Seq() <= lastSeq {
				return Errf("%s is already recorded.", in.Kind.Label())
			}
			return Errf("Record %s first.", domain.Milestones[lastSeq].Label())
		}
		if lastAt != nil && in.At.Before(*lastAt) {
			return Errf("%s can't be earlier than the previous milestone (%s).", in.Kind.Label(), fmtTime(*lastAt))
		}
		if _, err := tx.Exec(ctx, `INSERT INTO shipment_milestones(container_id,tender_id,kind,seq,occurred_at,reference,note,recorded_by) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			cid, in.TenderID, in.Kind, in.Kind.Seq(), in.At, in.Reference, in.Note, actor.ID); err != nil {
			return err
		}
		summary := fmt.Sprintf("%s · %s", tref, in.Kind.Label())
		if in.Reference != "" {
			summary += " · ref " + in.Reference
		}
		if err := a.Audit(ctx, tx, actor, "shipment.milestone", "tender", in.TenderID, summary, in); err != nil {
			return err
		}
		// Tell every factory in the container, and Eimsky.
		rows, err := tx.Query(ctx, `SELECT DISTINCT company_id, id, ref FROM bookings WHERE container_id=$1 AND status='booked'`, cid)
		if err != nil {
			return err
		}
		type bk struct {
			company, id int64
			ref         string
		}
		var bks []bk
		for rows.Next() {
			var b bk
			if err := rows.Scan(&b.company, &b.id, &b.ref); err != nil {
				rows.Close()
				return err
			}
			bks = append(bks, b)
		}
		rows.Close()
		email := in.Kind == domain.MsVesselDeparted || in.Kind == domain.MsArrivedColombo || in.Kind == domain.MsDestuffedReady
		for _, b := range bks {
			body := fmt.Sprintf("%s: %s on %s.", b.ref, in.Kind.Label(), fmtTime(in.At))
			if in.Kind == domain.MsDestuffedReady {
				body += " Your cargo is ready for collection at the Colombo CFS."
			}
			if err := a.NotifyCompany(ctx, tx, b.company, Note{Title: in.Kind.Short() + ": " + b.ref, Body: body, Link: fmt.Sprintf("/f/bookings/%d#shipment", b.id), Email: email}); err != nil {
				return err
			}
		}
		return a.NotifyStaff(ctx, tx, Note{Title: summary, Link: fmt.Sprintf("/ops/tenders/%d", in.TenderID)})
	})
	if err != nil {
		return nil, err
	}
	return a.ContainerTimeline(ctx, cid)
}

// ShipProgress is a one-line summary of an awarded container's milestones,
// for lists and cards.
type ShipProgress struct {
	Done   int
	Total  int
	Latest domain.MilestoneKind // "" when nothing is recorded yet
	At     *time.Time           // when Latest happened
}

func (p *ShipProgress) Complete() bool { return p.Done >= p.Total }

// Pct is the share of milestones recorded, 0–100.
func (p *ShipProgress) Pct() float64 { return float64(p.Done) / float64(p.Total) * 100 }

// LatestLabel is the short name of the most recent milestone, or a hint
// about the first one.
func (p *ShipProgress) LatestLabel() string {
	if p.Latest == "" {
		return "Awaiting cargo at origin CFS"
	}
	return p.Latest.Short()
}

// NextLabel is the short name of the step still to record, or "".
func (p *ShipProgress) NextLabel() string {
	if p.Complete() {
		return ""
	}
	return domain.Milestones[p.Done].Short()
}

// ShipmentProgress summarises the milestones of every awarded container in
// ids. Containers without an awarded tender are left out of the map.
func (a *App) ShipmentProgress(ctx context.Context, ids []int64) (map[int64]*ShipProgress, error) {
	out := map[int64]*ShipProgress{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := a.DB.Query(ctx, `SELECT t.container_id, count(m.id), COALESCE(max(m.seq),0), max(m.occurred_at)
		FROM tenders t LEFT JOIN shipment_milestones m ON m.container_id=t.container_id
		WHERE t.status='awarded' AND t.container_id = ANY($1) GROUP BY t.container_id`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int64
		var n, seq int
		var at *time.Time
		if err := rows.Scan(&cid, &n, &seq, &at); err != nil {
			return nil, err
		}
		p := &ShipProgress{Done: n, Total: len(domain.Milestones), At: at}
		if seq > 0 {
			p.Latest = domain.Milestones[seq-1]
		}
		out[cid] = p
	}
	return out, rows.Err()
}
