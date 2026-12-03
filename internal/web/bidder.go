package web

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/itsmepava/container/internal/app"
	"github.com/itsmepava/container/internal/domain"
	"github.com/itsmepava/container/internal/files"
)

// The bidder portal (/b) is the web version of the forwarder mobile app:
// the same account (phone number and one-time code), the same tenders, sealed
// bids and awards. Office staff use it on a computer; the app adds push alerts.

func (s *Server) bidderAuthRoutes(r chi.Router) {
	r.Get("/b/login", s.bidderLoginPage)
	r.Post("/b/login", s.bidderLoginPost)
	r.Post("/b/verify", s.bidderVerify)
}

func (s *Server) bidderRoutes(r chi.Router) {
	r.Get("/", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/b/tenders", http.StatusSeeOther) })
	r.Get("/profile", s.bidderProfile)
	r.Post("/profile", s.bidderProfileSave)
	r.Post("/lanes", s.bidderLanes)
	r.Post("/documents", s.bidderCompanyDoc)
	r.Post("/submit", s.bidderSubmit)
	r.Group(func(r chi.Router) {
		r.Use(s.bidderApproved)
		r.Get("/tenders", s.bidderTenders)
		r.Get("/tenders/{id}", s.bidderTender)
		r.Post("/tenders/{id}/bid", s.bidderBid)
		r.Post("/tenders/{id}/withdraw", s.bidderWithdraw)
		r.Get("/tenders/{id}/award", s.bidderAward)
		r.Post("/tenders/{id}/documents", s.bidderTenderDoc)
		r.Post("/tenders/{id}/milestones", s.bidderMilestone)
	})
}

// bidderApproved sends forwarders who aren't approved yet to their registration.
func (s *Server) bidderApproved(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u := userOf(r); u.CompanyID == 0 || u.CompanyStatus != "approved" {
			http.Redirect(w, r, "/b/profile", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ---------- Sign in with a phone code ----------

type phoneLoginData struct {
	Phone   string
	Step    string // phone, code
	DevCode string
}

func (s *Server) bidderLoginPage(w http.ResponseWriter, r *http.Request) {
	if u := userOf(r); u != nil {
		http.Redirect(w, r, homeFor(u), http.StatusSeeOther)
		return
	}
	p := s.page(r, "Forwarder sign in", phoneLoginData{Step: "phone"})
	p.Layout = "auth"
	s.render(w, r, "auth/phone", p)
}

func (s *Server) bidderLoginPost(w http.ResponseWriter, r *http.Request) {
	d := phoneLoginData{Phone: strings.TrimSpace(r.FormValue("phone")), Step: "phone"}
	show := func(msg string) {
		p := s.page(r, "Forwarder sign in", d)
		p.Layout = "auth"
		if msg != "" {
			p.Flash = &Flash{Kind: "bad", Msg: msg}
		}
		s.render(w, r, "auth/phone", p)
	}
	if !s.limiter.Allow("otp:"+clientIP(r), 10, 15*time.Minute) {
		show("Too many codes requested. Wait a few minutes and try again.")
		return
	}
	phone, dev, err := s.app.RequestOTP(r.Context(), d.Phone)
	if err != nil {
		msg, ok := app.IsUserError(err)
		if !ok {
			s.app.Log.Error("otp", "err", err)
			msg = "Something went wrong. Please try again."
		}
		show(msg)
		return
	}
	d.Phone, d.Step, d.DevCode = phone, "code", dev
	show("")
}

func (s *Server) bidderVerify(w http.ResponseWriter, r *http.Request) {
	d := phoneLoginData{Phone: strings.TrimSpace(r.FormValue("phone")), Step: "code"}
	if !s.limiter.Allow("verify:"+clientIP(r), 20, 15*time.Minute) {
		s.fail(w, r, app.Errf("Too many tries. Wait a few minutes and try again."), "/b/login")
		return
	}
	u, _, err := s.app.VerifyOTP(r.Context(), d.Phone, strings.TrimSpace(r.FormValue("code")))
	if err != nil {
		msg, ok := app.IsUserError(err)
		if !ok {
			s.app.Log.Error("verify", "err", err)
			msg = "Something went wrong. Please try again."
		}
		p := s.page(r, "Forwarder sign in", d)
		p.Layout, p.Flash = "auth", &Flash{Kind: "bad", Msg: msg}
		w.WriteHeader(http.StatusUnauthorized)
		s.render(w, r, "auth/phone", p)
		return
	}
	if !u.IsForwarder() {
		s.fail(w, r, app.Errf("This number belongs to an Eimsky staff or factory account. Sign in with your email instead."), "/login")
		return
	}
	tok, err := s.app.CreateSession(r.Context(), u, "web", r.UserAgent())
	if err != nil {
		s.fail(w, r, err, "/b/login")
		return
	}
	s.setSession(w, tok)
	http.Redirect(w, r, homeFor(u), http.StatusSeeOther)
}

// ---------- Tenders ----------

type bidderListData struct {
	Tab     string
	Tenders []*app.ForwarderTender
	Counts  map[string]int
	Ship    map[int64]*app.ShipProgress // awarded containers' milestones
}

func (s *Server) bidderTenders(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := userOf(r)
	tab := r.URL.Query().Get("tab")
	if tab != "mine" && tab != "awarded" {
		tab = "open"
	}
	d := bidderListData{Tab: tab, Counts: map[string]int{}}
	for _, sc := range []string{"open", "mine", "awarded"} {
		ts, err := s.app.ForwarderTenders(ctx, u, sc)
		if err != nil {
			s.fail(w, r, err, "")
			return
		}
		d.Counts[sc] = len(ts)
		if sc == tab {
			d.Tenders = ts
		}
	}
	var ids []int64
	for _, t := range d.Tenders {
		if t.Result == "won" {
			ids = append(ids, t.ContainerID)
		}
	}
	d.Ship, _ = s.app.ShipmentProgress(ctx, ids)
	title := map[string]string{"open": "Open tenders", "mine": "My bids", "awarded": "Awarded to you"}[tab]
	s.render(w, r, "bidder/tenders", s.page(r, title, d))
}

type bidderTenderData struct {
	T    *app.ForwarderTender
	Open bool
}

func (s *Server) bidderTender(w http.ResponseWriter, r *http.Request) {
	ft, err := s.app.ForwarderTenderByID(r.Context(), userOf(r), idParam(r, "id"))
	if err != nil {
		s.fail(w, r, err, "/b/tenders")
		return
	}
	d := bidderTenderData{T: ft, Open: ft.AcceptingBids(s.app.Now())}
	s.render(w, r, "bidder/tender", s.page(r, ft.Ref, d))
}

func (s *Server) bidderBid(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	inc := map[domain.Inclusion]bool{}
	for _, i := range domain.Inclusions {
		inc[i] = r.FormValue("inc_"+string(i)) == "on"
	}
	in := app.BidInput{TenderID: id, AmountCents: domain.Cents(formFloat(r, "amount")), VesselID: formInt(r, "vessel"), Includes: inc, Note: r.FormValue("note")}
	if _, err := s.app.PlaceBid(r.Context(), userOf(r), in); err != nil {
		s.fail(w, r, err, fmt.Sprintf("/b/tenders/%d", id))
		return
	}
	s.done(w, r, fmt.Sprintf("Sealed bid of USD %s saved. You can change it until bidding closes.", domain.MoneyShort(in.AmountCents)), fmt.Sprintf("/b/tenders/%d", id))
}

func (s *Server) bidderWithdraw(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	if err := s.app.WithdrawBid(r.Context(), userOf(r), id); err != nil {
		s.fail(w, r, err, fmt.Sprintf("/b/tenders/%d", id))
		return
	}
	s.done(w, r, "Bid withdrawn.", fmt.Sprintf("/b/tenders/%d", id))
}

func (s *Server) bidderAward(w http.ResponseWriter, r *http.Request) {
	d, err := s.app.AwardDetailFor(r.Context(), userOf(r), idParam(r, "id"))
	if err != nil {
		s.fail(w, r, err, "/b/tenders?tab=awarded")
		return
	}
	s.render(w, r, "bidder/award", s.page(r, "Award · "+d.Tender.Ref, d))
}

func (s *Server) bidderTenderDoc(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	back := fmt.Sprintf("/b/tenders/%d/award", id)
	data, ct, name, err := s.readUploadForm(r)
	if err != nil {
		s.fail(w, r, err, back)
		return
	}
	kind := r.FormValue("kind")
	if kind != "bl_copy" {
		kind = "booking_confirmation"
	}
	if _, err := s.app.UploadDoc(r.Context(), userOf(r), "tender", id, kind, name, data, ct); err != nil {
		s.fail(w, r, err, back)
		return
	}
	s.done(w, r, app.DocKindLabel(kind)+" uploaded. Eimsky and the shippers have been told.", back)
}

// ---------- Company profile and registration ----------

type bidderProfileData struct {
	Reg      app.RegistrationState
	Company  *app.Company
	Lanes    []*app.Lane
	LaneOn   map[int64]bool
	Docs     map[string]*app.Document
	DocKinds []string
}

func (s *Server) bidderProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := userOf(r)
	d := bidderProfileData{LaneOn: map[int64]bool{}, Docs: map[string]*app.Document{}, DocKinds: []string{"br_certificate", "ff_licence", "origin_agent"}}
	var err error
	if d.Reg, err = s.app.Registration(ctx, u); err != nil {
		s.fail(w, r, err, "")
		return
	}
	d.Lanes, _ = s.app.Lanes(ctx, true)
	if u.CompanyID != 0 {
		if d.Company, err = s.app.CompanyByID(ctx, u.CompanyID); err == nil {
			for _, id := range d.Company.LaneIDs {
				d.LaneOn[id] = true
			}
		}
		if ds, err := s.app.DocsFor(ctx, "company", u.CompanyID); err == nil {
			for _, x := range ds {
				d.Docs[x.Kind] = x
			}
		}
	}
	s.render(w, r, "bidder/profile", s.page(r, "Company profile", d))
}

func (s *Server) bidderProfileSave(w http.ResponseWriter, r *http.Request) {
	_, err := s.app.SaveForwarderProfile(r.Context(), userOf(r), app.ForwarderProfile{CompanyName: r.FormValue("company"), RegNumber: r.FormValue("reg"), ContactName: r.FormValue("name"), Email: r.FormValue("email")})
	if err != nil {
		s.fail(w, r, err, "/b/profile")
		return
	}
	s.done(w, r, "Company details saved.", "/b/profile")
}

func (s *Server) bidderLanes(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	var ids []int64
	for _, v := range r.Form["lane"] {
		if id := parseInt64(v); id > 0 {
			ids = append(ids, id)
		}
	}
	if err := s.app.SetForwarderLanes(r.Context(), userOf(r), ids); err != nil {
		s.fail(w, r, err, "/b/profile")
		return
	}
	s.done(w, r, "Lanes saved. You'll be invited to tenders on these lanes.", "/b/profile")
}

func (s *Server) bidderCompanyDoc(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	if u.CompanyID == 0 {
		s.fail(w, r, app.Errf("Add your company details first."), "/b/profile")
		return
	}
	data, ct, name, err := s.readUploadForm(r)
	if err != nil {
		s.fail(w, r, err, "/b/profile")
		return
	}
	if _, err := s.app.UploadDoc(r.Context(), u, "company", u.CompanyID, r.FormValue("kind"), name, data, ct); err != nil {
		s.fail(w, r, err, "/b/profile")
		return
	}
	s.done(w, r, app.DocKindLabel(r.FormValue("kind"))+" uploaded.", "/b/profile")
}

func (s *Server) bidderSubmit(w http.ResponseWriter, r *http.Request) {
	if err := s.app.SubmitForwarder(r.Context(), userOf(r)); err != nil {
		s.fail(w, r, err, "/b/profile")
		return
	}
	s.done(w, r, "Registration sent. Eimsky checks new forwarders within one working day and emails you.", "/b/profile")
}

// readUploadForm reads a multipart "file" field (PDF, JPG or PNG, up to 10 MB).
func (s *Server) readUploadForm(r *http.Request) ([]byte, string, string, error) {
	if err := r.ParseMultipartForm(12 << 20); err != nil {
		return nil, "", "", app.Errf("That file is too large. The limit is 10 MB.")
	}
	if r.FormValue("sample") == "1" {
		return s.app.SampleDoc(r.FormValue("kind"))
	}
	f, hdr, err := r.FormFile("file")
	if err != nil {
		return nil, "", "", app.Errf("Choose a file to upload.")
	}
	defer f.Close()
	data, ct, err := files.Sniff(f)
	if err != nil {
		if err == files.ErrTooLarge {
			return nil, "", "", app.Errf("That file is larger than 10 MB.")
		}
		return nil, "", "", app.Errf("Only PDF, JPG or PNG files are accepted.")
	}
	return data, ct, hdr.Filename, nil
}

// bidderMilestone records the next post-B/L milestone for a won container.
func (s *Server) bidderMilestone(w http.ResponseWriter, r *http.Request) {
	id := idParam(r, "id")
	back := fmt.Sprintf("/b/tenders/%d/award#shipment", id)
	if err := s.recordMilestone(r, id); err != nil {
		s.fail(w, r, err, back)
		return
	}
	s.done(w, r, "Milestone recorded. The factories in this container have been told.", back)
}

// recordMilestone reads the milestone form (kind, at, reference, note) and records it.
func (s *Server) recordMilestone(r *http.Request, tenderID int64) error {
	in := app.MilestoneInput{TenderID: tenderID, Kind: domain.MilestoneKind(r.FormValue("kind")), Reference: r.FormValue("reference"), Note: r.FormValue("note")}
	if v := strings.TrimSpace(r.FormValue("at")); v != "" {
		t, err := time.ParseInLocation("2006-01-02T15:04", v, domain.Colombo)
		if err != nil {
			return app.Errf("Enter the date and time it happened.")
		}
		in.At = t
	}
	_, err := s.app.RecordMilestone(r.Context(), userOf(r), in)
	return err
}
