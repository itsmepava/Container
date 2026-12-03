package web

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/itsmepava/container/internal/app"
	"github.com/itsmepava/container/internal/domain"
)

func (s *Server) opsRoutes(r chi.Router) {
	r.Get("/", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/ops/pools", http.StatusSeeOther) })
	r.Get("/pools", s.poolsPage)
	r.Post("/sailings/{id}/decide", s.decide)
	r.Get("/plan", s.planIndex)
	r.Get("/sailings/{id}/plan", s.planPage)
	r.Post("/sailings/{id}/vessel", s.planVessel)
	r.Post("/sailings/{id}/autoplace", s.planAutoplace)
	r.Post("/sailings/{id}/containers", s.planAddContainer)
	r.Post("/sailings/{id}/lock", s.planLock)
	r.Post("/containers/{id}", s.planUpdateContainer)
	r.Post("/containers/{id}/remove", s.planRemoveContainer)
	r.Post("/bookings/{id}/place", s.planPlace)
	r.Post("/bookings/{id}/move", s.planMove)
	r.Post("/bookings/{id}/roll", s.planRoll)
	r.Post("/bookings/{id}/remove", s.planRemoveBooking)
	r.Post("/sailings/{id}/bookings", s.planAddBooking)
	r.Post("/sailings/{id}/convert", s.planConvert)
	r.Post("/lanes/{id}/sailings", s.planAddSailing)
	r.Post("/lanes/{id}/options", s.planAddOption)
	r.Post("/lanes/{id}/money", s.planMoney)
	r.Post("/lane-options/{id}/remove", s.planRemoveOption)
	r.Get("/tenders", s.tendersPage)
	r.Get("/tenders/{id}", s.tenderPage)
	r.Post("/tenders/{id}/award", s.tenderAward)
	r.Post("/tenders/{id}/extend", s.tenderExtend)
	r.Post("/tenders/{id}/close", s.tenderClose)
	r.Post("/tenders/{id}/fallback", s.tenderFallback)
	r.Post("/tenders/{id}/coload", s.tenderCoload)
	r.Get("/payables", s.payablesPage)
	r.Post("/tenders/{id}/payout", s.tenderPayout)
	r.Post("/tenders/{id}/invite", s.tenderInvite)
	r.Post("/tenders/{id}/docs", s.tenderUpload)
	r.Post("/tenders/{id}/milestones", s.opsMilestone)
	r.Get("/bookings", s.opsBookings)
	r.Get("/bookings/{id}", s.opsBooking)
	r.Post("/bookings/{id}/docs", s.opsBookingUpload)
	r.Post("/bookings/{id}/cancel", s.opsBookingCancel)
	r.Get("/invoices", s.opsInvoices)
	r.Get("/invoices/{id}.pdf", s.opsInvoicePDF)
	r.Post("/invoices/{id}/paid", s.opsInvoicePaid)
}

// ---------- Pools ----------

type poolsData struct {
	Year, Week   int
	PrevY, PrevW int
	NextY, NextW int
	Cards        []app.PoolCard
	Selected     *app.PoolCard
	Plan         *app.Planner
	NextDecision *app.PoolCard
	Attention    []app.Attention
}

func (s *Server) poolsPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()
	y, wk := domain.ISOWeek(s.app.Now().AddDate(0, 0, 7))
	if v, err := strconv.Atoi(q.Get("week")); err == nil && v > 0 {
		wk = v
		if yy, err := strconv.Atoi(q.Get("year")); err == nil {
			y = yy
		}
	}
	d := poolsData{Year: y, Week: wk}
	d.PrevY, d.PrevW = domain.ISOWeek(domain.WeekStart(y, wk).AddDate(0, 0, -7))
	d.NextY, d.NextW = domain.ISOWeek(domain.WeekStart(y, wk).AddDate(0, 0, 7))
	cards, err := s.app.PoolsBoard(ctx, y, wk)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	d.Cards = cards
	sel := parseInt64(q.Get("s"))
	for i := range d.Cards {
		c := &d.Cards[i]
		if c.Sailing.ID == sel {
			d.Selected = c
		}
		if c.Sailing.Status == "open" && (d.NextDecision == nil || c.Sailing.PlanLockAt.Before(d.NextDecision.Sailing.PlanLockAt)) {
			d.NextDecision = c
		}
	}
	if d.Selected == nil {
		for i := range d.Cards {
			if d.Cards[i].Badge == "DECIDE" {
				d.Selected = &d.Cards[i]
				break
			}
		}
	}
	if d.Selected == nil && len(d.Cards) > 0 {
		d.Selected = &d.Cards[0]
	}
	if d.Selected != nil {
		if d.Plan, err = s.app.Planner(ctx, d.Selected.Sailing.ID); err != nil {
			s.fail(w, r, err, "")
			return
		}
	}
	d.Attention, _ = s.app.OpsAttention(ctx, userOf(r))
	p := s.page(r, fmt.Sprintf("Import lane pools · Week %d", wk), d)
	s.render(w, r, "ops/pools", p)
}

func (s *Server) decide(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	opt := r.FormValue("option")
	if err := s.app.Decide(r.Context(), userOf(r), id, opt); err != nil {
		s.fail(w, r, err, "")
		return
	}
	switch opt {
	case "coload":
		s.done(w, r, "Every lot on this sailing goes with the co-load partner. Shippers have been told their cost.", "")
	case "roll":
		s.done(w, r, "Every lot moved to the next sailing and the shippers were told. Their cost caps stay the same.", "")
	case "hybrid":
		s.done(w, r, "Switched to a smaller box; lots that didn't fit are co-loaded. Review the plan, then lock it.", fmt.Sprintf("/ops/sailings/%d/plan", id))
	default:
		s.done(w, r, "Own box it is. Finish the plan, then finalize the FCL to open bidding.", fmt.Sprintf("/ops/sailings/%d/plan", id))
	}
}

// ---------- Load planner ----------

func (s *Server) planIndex(w http.ResponseWriter, r *http.Request) {
	f := SailingOpen(s.app.Now())
	f.LaneID = parseInt64(r.URL.Query().Get("lane"))
	ss, err := s.app.Sailings(r.Context(), f)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	var best *app.Sailing
	for _, x := range ss {
		if x.Status == "open" && (best == nil || x.PlanLockAt.Before(best.PlanLockAt)) {
			best = x
		}
	}
	if best == nil && len(ss) > 0 {
		best = ss[len(ss)-1]
	}
	if best == nil {
		s.done(w, r, "", "/admin/lanes")
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/ops/sailings/%d/plan", best.ID), http.StatusSeeOther)
}

func SailingOpen(now time.Time) app.SailingFilter {
	return app.SailingFilter{FromWeek: now.AddDate(0, 0, -14)}
}

type planData struct {
	P          *app.Planner
	Lanes      []*app.Lane
	Sailings   []*app.Sailing
	NextPlan   *app.Planner
	MoveLot    *app.PlannedLot
	Cards      []app.PoolCard
	Factories  []*app.Company
	DefaultETD string // add-a-sailing form: a week from today
	OpenManual bool   // manual placement section starts open
	ShowOpt    int64  // container option whose load is shown first
	Locked     bool
	Specs      []domain.ContainerSpec
	Stowage    float64
}

func (s *Server) planPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := idParam(r, "id")
	p, err := s.app.Planner(ctx, id)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	d := planData{P: p, Locked: p.Sailing.Status != "open", Specs: p.Specs, Stowage: s.app.Settings(ctx).Stowage}
	d.Lanes, _ = s.app.Lanes(ctx, false)
	d.Sailings, _ = s.app.Sailings(ctx, app.SailingFilter{LaneID: p.Sailing.Lane.ID, FromWeek: s.app.Now().AddDate(0, 0, -28)})
	d.Cards, _ = s.app.LanePoolCards(ctx, d.Sailings)
	d.Factories, _ = s.app.Companies(ctx, "factory", "approved", "")
	d.DefaultETD = s.app.Now().In(domain.Colombo).AddDate(0, 0, 7).Format("2006-01-02")
	d.OpenManual = r.URL.Query().Get("lot") != ""
	d.ShowOpt = showOption(p)
	if p.NextSailing != nil {
		d.NextPlan, _ = s.app.Planner(ctx, p.NextSailing.ID)
	}
	lot := parseInt64(r.URL.Query().Get("lot"))
	for i := range p.All {
		if p.All[i].Booking.ID == lot {
			d.MoveLot = &p.All[i]
		}
	}
	if d.MoveLot == nil && len(p.Unplaced) > 0 {
		d.MoveLot = &p.Unplaced[0]
	}
	title := fmt.Sprintf("Plan · %s · %s", p.Sailing.Lane.Short(), p.Sailing.Label())
	s.render(w, r, "ops/plan", s.page(r, title, d))
}

func planURL(id int64) string { return fmt.Sprintf("/ops/sailings/%d/plan", id) }

func (s *Server) planVessel(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	if err := s.app.ChooseVessel(r.Context(), userOf(r), id, formInt(r, "vessel")); err != nil {
		s.fail(w, r, err, planURL(id))
		return
	}
	s.done(w, r, "Vessel updated.", planURL(id))
}

func (s *Server) planAutoplace(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	n, err := s.app.AutoPlace(r.Context(), userOf(r), id)
	if err != nil {
		s.fail(w, r, err, planURL(id))
		return
	}
	s.done(w, r, fmt.Sprintf("Placed %d lot(s) in booking order.", n), planURL(id))
}

func (s *Server) planAddContainer(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	if err := s.app.AddContainer(r.Context(), userOf(r), id, r.FormValue("box"), domain.Grade(r.FormValue("grade"))); err != nil {
		s.fail(w, r, err, planURL(id))
		return
	}
	s.done(w, r, "Container added. Place lots in it from the requests list, or use Auto-place.", planURL(id))
}

func (s *Server) planUpdateContainer(w http.ResponseWriter, r *http.Request) {
	c, err := s.app.ContainerByID(r.Context(), idParam(r, "id"))
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	box, grade := r.FormValue("box"), domain.Grade(r.FormValue("grade"))
	if box == "" {
		box = c.BoxCode
	}
	if grade == "" {
		grade = c.Grade
	}
	removed, err := s.app.UpdateContainer(r.Context(), userOf(r), c.ID, box, grade)
	if err != nil {
		s.fail(w, r, err, planURL(c.SailingID))
		return
	}
	msg := fmt.Sprintf("Container %d is now a %s, grade %s.", c.Seq, box, grade)
	if removed > 0 {
		msg += fmt.Sprintf(" %d lot(s) no longer fit and are waiting to be placed.", removed)
		s.flash(w, "warn", msg)
		http.Redirect(w, r, planURL(c.SailingID), http.StatusSeeOther)
		return
	}
	s.done(w, r, msg, planURL(c.SailingID))
}

func (s *Server) planRemoveContainer(w http.ResponseWriter, r *http.Request) {
	c, err := s.app.ContainerByID(r.Context(), idParam(r, "id"))
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	if err := s.app.RemoveContainer(r.Context(), userOf(r), c.ID); err != nil {
		s.fail(w, r, err, planURL(c.SailingID))
		return
	}
	s.done(w, r, "Container removed; its lots are waiting to be placed.", planURL(c.SailingID))
}

func (s *Server) planPlace(w http.ResponseWriter, r *http.Request) {
	if err := s.app.PlaceLot(r.Context(), userOf(r), idParam(r, "id"), formInt(r, "container")); err != nil {
		s.fail(w, r, err, "")
		return
	}
	s.done(w, r, "Lot moved.", "")
}

func (s *Server) planMove(w http.ResponseWriter, r *http.Request) {
	in := app.MoveInput{BookingID: idParam(r, "id"), Target: r.FormValue("target"), BoxCode: r.FormValue("box"), Reason: r.FormValue("reason"), AskShipper: r.FormValue("ask") == "on"}
	if err := s.app.RequestMove(r.Context(), userOf(r), in); err != nil {
		s.fail(w, r, err, "")
		return
	}
	msg := "Lot moved and the shipper told."
	if in.AskShipper {
		msg = "Request sent. The shipper sees it on their booking and by email."
	}
	s.done(w, r, msg, "")
}

func (s *Server) planLock(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	ids, err := s.app.LockAndTender(r.Context(), userOf(r), id)
	if err != nil {
		s.fail(w, r, err, planURL(id))
		return
	}
	if len(ids) == 1 {
		s.done(w, r, "FCL finalized. Forwarders on this lane have been notified and can bid now.", fmt.Sprintf("/ops/tenders/%d", ids[0]))
		return
	}
	s.done(w, r, fmt.Sprintf("FCL finalized. %d tenders are open for bidding.", len(ids)), "/ops/tenders?status=open")
}

// ---------- Tenders ----------

func (s *Server) tendersPage(w http.ResponseWriter, r *http.Request) {
	st := r.URL.Query().Get("status")
	if st == "" && r.URL.Query().Get("all") == "" {
		st = ""
	}
	ts, err := s.app.TenderList(r.Context(), st)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	var ids []int64
	for _, t := range ts {
		if t.Status == "awarded" {
			ids = append(ids, t.ContainerID)
		}
	}
	ship, _ := s.app.ShipmentProgress(r.Context(), ids)
	s.render(w, r, "ops/tenders", s.page(r, "Forwarder bids", map[string]any{"Tenders": ts, "Status": st, "Ship": ship}))
}

type tenderData struct {
	Fallback   *app.FallbackOffer
	V          *app.TenderView
	Forwarders []*app.Company
	Docs       []*app.Document
	Missing    map[int64][]string
	Timeline   *app.Timeline // post-B/L milestones once awarded
}

func (s *Server) tenderPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := idParam(r, "id")
	v, err := s.app.TenderView(ctx, id, parseInt64(r.URL.Query().Get("bid")))
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	d := tenderData{V: v, Fallback: s.app.Fallback(ctx, v.Tender)}
	d.Timeline, _ = s.app.ContainerTimeline(ctx, v.Tender.ContainerID)
	all, _ := s.app.Companies(ctx, "forwarder", "approved", "")
	invited := map[string]bool{}
	for _, n := range v.Invited {
		invited[n] = true
	}
	for _, c := range all {
		if !invited[c.Name] {
			d.Forwarders = append(d.Forwarders, c)
		}
	}
	d.Docs, _ = s.app.DocsFor(ctx, "tender", id)
	var bs []*app.Booking
	for _, b := range v.Bills {
		bs = append(bs, &app.Booking{ID: b.BookingID})
	}
	// MissingDocs needs category; reload bookings.
	if full, err := s.app.SearchBookings(ctx, "", "", v.Tender.Sailing.ID, 500); err == nil {
		bs = full
	}
	d.Missing, _ = s.app.MissingDocs(ctx, bs)
	title := fmt.Sprintf("%s · %s · %s", v.Tender.Ref, v.Tender.Sailing.Lane.Short(), v.Tender.Sailing.Label())
	s.render(w, r, "ops/tender", s.page(r, title, d))
}

func tenderURL(id int64) string { return fmt.Sprintf("/ops/tenders/%d", id) }

func (s *Server) tenderAward(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	bid := formInt(r, "bid")
	if err := s.app.Award(r.Context(), userOf(r), id, bid, r.FormValue("reason")); err != nil {
		s.fail(w, r, err, fmt.Sprintf("%s?bid=%d", tenderURL(id), bid))
		return
	}
	s.done(w, r, "Awarded. The winner, the other bidders and every shipper have been told.", tenderURL(id))
}

func (s *Server) tenderExtend(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	if err := s.app.ExtendTender(r.Context(), userOf(r), id, formTime(r, "closes")); err != nil {
		s.fail(w, r, err, tenderURL(id))
		return
	}
	s.done(w, r, "Deadline updated and bidders notified.", tenderURL(id))
}

func (s *Server) tenderInvite(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	_ = r.ParseForm()
	n, err := s.app.InviteForwarders(r.Context(), userOf(r), id, formInts(r, "company"))
	if err != nil {
		s.fail(w, r, err, tenderURL(id))
		return
	}
	s.done(w, r, fmt.Sprintf("Invited %d forwarder(s).", n), tenderURL(id))
}

func (s *Server) tenderUpload(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	if err := s.uploadFromForm(r, "tender", id); err != nil {
		s.fail(w, r, err, tenderURL(id))
		return
	}
	s.done(w, r, "Document uploaded.", tenderURL(id))
}

// ---------- Bookings (staff) ----------

func (s *Server) opsBookings(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	pg, err := s.app.SearchBookingsPage(r.Context(), q.Get("q"), q.Get("status"), 0, pageParam(r), 0)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	missing, _ := s.app.MissingDocs(r.Context(), pg.Items)
	s.render(w, r, "ops/bookings", s.page(r, "Bookings", map[string]any{"Bookings": pg.Items, "Pager": pg, "Q": q.Get("q"), "Status": q.Get("status"), "Missing": missing}))
}

func (s *Server) opsBooking(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := userOf(r)
	b, err := s.app.BookingFor(ctx, u, idParam(r, "id"))
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	d := map[string]any{"B": b, "Steps": s.app.Progress(ctx, b)}
	d["Docs"], _ = s.app.BookingDocReqs(ctx, b)
	d["Invoice"], _ = s.app.InvoiceForBooking(ctx, u, b.ID)
	d["Audit"], _ = s.app.AuditList(ctx, "booking", b.ID, "", 50)
	d["Move"] = s.app.PendingMoveFor(ctx, b.ID)
	d["Company"], _ = s.app.CompanyByID(ctx, b.CompanyID)
	d["Contacts"], _ = s.app.UsersWhere(ctx, "u.company_id=$1 AND u.active", b.CompanyID)
	if b.ContainerID != 0 {
		d["TenderID"] = s.app.TenderForContainer(ctx, b.ContainerID)
		d["Timeline"], _ = s.app.ContainerTimeline(ctx, b.ContainerID)
	}
	s.render(w, r, "ops/booking", s.page(r, b.Ref, d))
}

func (s *Server) opsBookingUpload(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	if err := s.uploadFromForm(r, "booking", id); err != nil {
		s.fail(w, r, err, fmt.Sprintf("/ops/bookings/%d", id))
		return
	}
	s.done(w, r, "Document uploaded on the shipper's behalf.", fmt.Sprintf("/ops/bookings/%d", id))
}

func (s *Server) opsBookingCancel(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	if err := s.app.CancelBooking(r.Context(), userOf(r), id, r.FormValue("reason")); err != nil {
		s.fail(w, r, err, fmt.Sprintf("/ops/bookings/%d", id))
		return
	}
	s.done(w, r, "Booking cancelled.", fmt.Sprintf("/ops/bookings/%d", id))
}

// ---------- Invoices (staff) ----------

func (s *Server) opsInvoices(w http.ResponseWriter, r *http.Request) {
	st := r.URL.Query().Get("status")
	pg, err := s.app.InvoicesPage(r.Context(), 0, st, pageParam(r), 0)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	due, paid, _, err := s.app.InvoiceTotals(r.Context(), 0)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	s.render(w, r, "ops/invoices", s.page(r, "Invoices", map[string]any{"Invoices": pg.Items, "Pager": pg, "Status": st, "Due": due, "Paid": paid}))
}

func (s *Server) opsInvoicePDF(w http.ResponseWriter, r *http.Request) {
	inv, err := s.app.InvoiceByID(r.Context(), idParam(r, "id"))
	if err != nil {
		s.notFound(w, r)
		return
	}
	pdf, err := s.app.InvoicePDF(r.Context(), userOf(r), inv)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	serveFile(w, inv.Number+".pdf", "application/pdf", pdf, false)
}

func (s *Server) opsInvoicePaid(w http.ResponseWriter, r *http.Request) {
	paid := r.FormValue("paid") == "1"
	if err := s.app.MarkInvoicePaid(r.Context(), userOf(r), idParam(r, "id"), paid); err != nil {
		s.fail(w, r, err, "")
		return
	}
	s.done(w, r, "Invoice updated.", "")
}

func (s *Server) tenderClose(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	if err := s.app.CloseTenderNow(r.Context(), userOf(r), id); err != nil {
		s.fail(w, r, err, tenderURL(id))
		return
	}
	s.done(w, r, "Bidding closed. Review the bids and award the box.", tenderURL(id))
}

func (s *Server) tenderFallback(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	if err := s.app.AwardFallback(r.Context(), userOf(r), id); err != nil {
		s.fail(w, r, err, tenderURL(id))
		return
	}
	s.done(w, r, "Awarded at the pre-agreed fallback rate. The forwarder and every shipper have been told.", tenderURL(id))
}

func (s *Server) tenderCoload(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	if err := s.app.ColoadTender(r.Context(), userOf(r), id); err != nil {
		s.fail(w, r, err, tenderURL(id))
		return
	}
	s.done(w, r, "Every lot in this box goes with the co-load partner. Shippers have been told their cost.", tenderURL(id))
}

func (s *Server) payablesPage(w http.ResponseWriter, r *http.Request) {
	st := r.URL.Query().Get("status")
	ps, err := s.app.Payables(r.Context(), st)
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	var due, paid int64
	for _, p := range ps {
		if p.PaidAt == nil {
			due += p.AmountCents
		} else {
			paid += p.AmountCents
		}
	}
	s.render(w, r, "ops/payables", s.page(r, "Forwarder payables", map[string]any{"Items": ps, "Status": st, "Due": due, "Paid": paid}))
}

func (s *Server) tenderPayout(w http.ResponseWriter, r *http.Request) {
	if err := s.app.MarkPayout(r.Context(), userOf(r), idParam(r, "id"), r.FormValue("paid") == "1", r.FormValue("ref")); err != nil {
		s.fail(w, r, err, "")
		return
	}
	s.done(w, r, "Payment record updated.", "")
}

// ---------- Load planner: visualizer workflow ----------

func (s *Server) planRoll(w http.ResponseWriter, r *http.Request) {
	if err := s.app.Roll(r.Context(), userOf(r), idParam(r, "id")); err != nil {
		s.fail(w, r, err, "")
		return
	}
	s.done(w, r, "Roll requested. The shipper is asked to move to the next sailing; their cost cap stays.", "")
}

func (s *Server) planRemoveBooking(w http.ResponseWriter, r *http.Request) {
	sid, err := s.app.OpsRemoveBooking(r.Context(), userOf(r), idParam(r, "id"))
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	s.done(w, r, "Booking removed and the shipper told.", planURL(sid))
}

func (s *Server) planAddBooking(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	in := app.OpsBookingInput{SailingID: id, CompanyID: formInt(r, "company"), CBM: formFloat(r, "cbm"), Kg: formFloat(r, "kg"), Category: domain.Category(r.FormValue("category"))}
	if _, err := s.app.OpsAddBooking(r.Context(), userOf(r), in); err != nil {
		s.fail(w, r, err, planURL(id))
		return
	}
	s.done(w, r, "Booking added to this lane. The shipper has been told.", planURL(id))
}

func (s *Server) planConvert(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	msg, err := s.app.ConvertToFCL(r.Context(), userOf(r), id, formInt(r, "option"))
	if err != nil {
		s.fail(w, r, err, planURL(id))
		return
	}
	s.done(w, r, msg, planURL(id))
}

func (s *Server) planAddSailing(w http.ResponseWriter, r *http.Request) {
	lane := idParam(r, "id")
	etd, _ := time.ParseInLocation("2006-01-02", r.FormValue("etd"), domain.Colombo)
	id, err := s.app.AddSailingQuick(r.Context(), userOf(r), app.QuickSailingInput{LaneID: lane, Vessel: r.FormValue("vessel"), Voyage: r.FormValue("voyage"), ETD: etd, CutoffDays: int(formInt(r, "cutoff"))})
	if err != nil {
		s.fail(w, r, err, "")
		return
	}
	s.done(w, r, "Sailing added.", planURL(id))
}

func (s *Server) planAddOption(w http.ResponseWriter, r *http.Request) {
	if err := s.app.AddLaneOption(r.Context(), userOf(r), idParam(r, "id"), r.FormValue("box"), domain.Grade(r.FormValue("grade")), formFloat(r, "cost")); err != nil {
		s.fail(w, r, err, "")
		return
	}
	s.done(w, r, "Container option added.", "")
}

func (s *Server) planRemoveOption(w http.ResponseWriter, r *http.Request) {
	if _, err := s.app.RemoveLaneOption(r.Context(), userOf(r), idParam(r, "id")); err != nil {
		s.fail(w, r, err, "")
		return
	}
	s.done(w, r, "Container option removed.", "")
}

func (s *Server) planMoney(w http.ResponseWriter, r *http.Request) {
	if err := s.app.SavePlannerMoney(r.Context(), userOf(r), idParam(r, "id"), formFloat(r, "eff"), formFloat(r, "sell"), formFloat(r, "hand")); err != nil {
		s.fail(w, r, err, "")
		return
	}
	s.done(w, r, "Loading and money saved.", "")
}

// showOption picks the container option to draw first: the one Container 1
// uses, else the best, else the first.
func showOption(p *app.Planner) int64 {
	if pb := p.PrimaryBox(); pb != nil {
		for _, f := range p.Fleet {
			if f.Option.Spec.Code == pb.Container.BoxCode && f.Option.Grade == pb.Container.Grade && (p.Converted || p.Sailing.Status != "open") {
				return f.Option.ID
			}
		}
	}
	if b := p.BestFleetPlan(); b != nil {
		return b.Option.ID
	}
	if len(p.Fleet) > 0 {
		return p.Fleet[0].Option.ID
	}
	return 0
}

// opsMilestone lets Eimsky staff record a milestone on the forwarder's behalf.
func (s *Server) opsMilestone(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	back := r.Referer()
	if back == "" {
		back = fmt.Sprintf("/ops/tenders/%d", id)
	}
	if err := s.recordMilestone(r, id); err != nil {
		s.fail(w, r, err, back)
		return
	}
	s.done(w, r, "Milestone recorded on the forwarder's behalf. The factories have been told.", back)
}
