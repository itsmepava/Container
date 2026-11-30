package app

import (
	"context"
	"fmt"
	"time"
)

// Attention is one item on the ops "Needs attention" list.
type Attention struct {
	Title, Detail string
	Href, Action  string
	Tone          string // bad, warn, info
	Due           *time.Time
}

// OpsAttention lists what ops should act on now: tenders to award, plans
// locking soon with lots still unplaced, documents missing close to the
// cut-off, open tenders without bids, and (for admins) companies to approve.
func (a *App) OpsAttention(ctx context.Context, u *User) ([]Attention, error) {
	var out []Attention
	now := a.Now()

	rows, err := a.DB.Query(ctx, `SELECT t.id, t.ref, (SELECT count(*) FROM bids WHERE tender_id=t.id), t.closes_at FROM tenders t WHERE t.status='closed' ORDER BY t.closes_at`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int64
		var ref string
		var n int
		var at time.Time
		if err := rows.Scan(&id, &ref, &n, &at); err != nil {
			rows.Close()
			return nil, err
		}
		detail := fmt.Sprintf("Bidding closed with %d sealed bid(s). Award it so the forwarder can book space.", n)
		if n == 0 {
			detail = "Bidding closed with no bids. Award it at the pre-agreed rate or co-load."
		}
		out = append(out, Attention{Title: "Award " + ref, Detail: detail, Href: fmt.Sprintf("/ops/tenders/%d", id), Action: "Award", Tone: "bad"})
	}
	rows.Close()

	ss, err := a.Sailings(ctx, SailingFilter{FromWeek: now.AddDate(0, 0, -7)})
	if err != nil {
		return nil, err
	}
	for _, s := range ss {
		if s.Status != "open" || s.PlanLockAt.Before(now.Add(-24*time.Hour)) || s.PlanLockAt.After(now.Add(7*24*time.Hour)) {
			continue
		}
		var lots, unplaced, missing int
		_ = a.DB.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE container_id IS NULL AND mode='pool') FROM bookings WHERE sailing_id=$1 AND status='booked'`, s.ID).Scan(&lots, &unplaced)
		if lots == 0 {
			continue
		}
		bs, _ := a.queryBookings(ctx, a.DB, `b.sailing_id=$1 AND b.status='booked' AND b.mode='pool'`, s.ID)
		if m, err := a.MissingDocs(ctx, bs); err == nil {
			for _, v := range m {
				if len(v) > 0 {
					missing++
				}
			}
		}
		lock := s.PlanLockAt
		detail := fmt.Sprintf("%d lots", lots)
		if unplaced > 0 {
			detail += fmt.Sprintf(", %d not in a container", unplaced)
		}
		if missing > 0 {
			detail += fmt.Sprintf(", %d shipper(s) missing documents", missing)
		}
		tone := "warn"
		if lock.Sub(now) < 24*time.Hour || unplaced > 0 {
			tone = "bad"
		}
		out = append(out, Attention{Title: fmt.Sprintf("Finalize %s · %s", s.Lane.Short(), s.Label()), Detail: detail + ".",
			Href: fmt.Sprintf("/ops/sailings/%d/plan", s.ID), Action: "Plan", Tone: tone, Due: &lock})
	}

	rows, err = a.DB.Query(ctx, `SELECT t.id, t.ref, t.closes_at FROM tenders t WHERE t.status='open' AND t.closes_at < $1
		AND NOT EXISTS (SELECT 1 FROM bids WHERE tender_id=t.id) ORDER BY t.closes_at`, now.Add(24*time.Hour))
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int64
		var ref string
		var at time.Time
		if err := rows.Scan(&id, &ref, &at); err != nil {
			rows.Close()
			return nil, err
		}
		due := at
		out = append(out, Attention{Title: "No bids yet on " + ref, Detail: "Bidding closes soon. Invite more forwarders or extend the deadline.",
			Href: fmt.Sprintf("/ops/tenders/%d", id), Action: "Open", Tone: "warn", Due: &due})
	}
	rows.Close()

	if u.IsAdmin() {
		if n := a.PendingApprovals(ctx); n > 0 {
			out = append(out, Attention{Title: fmt.Sprintf("%d compan%s waiting for approval", n, map[bool]string{true: "y", false: "ies"}[n == 1]),
				Detail: "New factories and forwarders can't book or bid until you approve them.", Href: "/admin/companies?status=pending", Action: "Review", Tone: "info"})
		}
	}
	return out, nil
}
