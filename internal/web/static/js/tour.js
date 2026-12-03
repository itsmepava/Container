// Guided tours: a short welcome per role on first sign-in, and a page tour
// for the key screens. Each step points at an element marked data-tour="…"
// (or shows in the middle of the screen when there is nothing to point at).
// Finished or skipped tours are saved on the user, so they don't come back;
// the "?" button in the top bar replays the tour for the current page.
(function () {
  "use strict";
  var body = document.body;
  if (!body || !body.hasAttribute("data-view")) return;
  var role = body.getAttribute("data-role") || "";
  var area = body.getAttribute("data-area") || "";
  var view = body.getAttribute("data-view") || "";
  var seen = (body.getAttribute("data-tours-seen") || "").split(",").filter(Boolean);
  function off() { try { return localStorage.getItem("eimsky:notour") === "1"; } catch (e) { return false; } }

  var isAdmin = role === "admin";
  var factoryAdmin = role === "factory_admin";

  // ---------- Tour content ----------
  var welcome = {
    factory: [
      { title: "Welcome to Eimsky", body: "Eimsky pools your LCL raw-material imports with other factories into full containers. You pay your share of one box, and never more than the estimate you see when you book." },
      { at: "nav:/f/home", title: "Your home page", body: "What needs doing (documents, holds to confirm, move requests) and how each shipment is going." },
      { at: "nav:/f/book", title: "1 · Book space", body: "Pick the lane and sailing week, then add your cargo: HS code, number of cartons or rolls, size in centimetres and kg each. You see the space left and your capped cost as you type." },
      { at: "nav:/f/bookings", title: "2 · Upload documents and follow progress", body: "Each booking shows any documents needed (an import licence for some cargo; a commercial invoice is optional) and a tracker: booked, FCL finalized, bids closed, awarded, invoiced, then the shipment's milestones until your cargo is ready for pickup. You get emails at each step." },
      { at: "nav:/f/invoices", title: "3 · Invoices", body: "Once a forwarder wins your box and your documents are complete, your invoice appears here as a PDF." },
      factoryAdmin ? { at: "nav:/f/team", title: "Your team", body: "Invite colleagues so they can book and upload documents for your factory." } : null,
      { at: "help", title: "Help is always here", body: "Click this button on any page for a quick tour of that page." }
    ],
    ops: [
      { title: "Welcome to Eimsky ops", body: "Your job: turn many small factory bookings into full containers, then get forwarders to bid on each box. This tour takes a minute." },
      { at: "nav:/ops/pools", title: "1 · Pools board", body: "Every sailing this week with its fill and plan-lock time. Below the break-even, choose co-load, a smaller box or roll to next week." },
      { at: "nav:/ops/plan", title: "2 · Load planner", body: "Pick the container that pays best, sort out lots that don't fit (roll, move or co-load), choose the vessel, then finalize the FCL. That opens a sealed tender." },
      { at: "nav:/ops/tenders", title: "3 · Bids", body: "Forwarders bid from the mobile app. When bidding closes, award the lowest compliant bid. Any other choice needs a written reason and can't push a shipper over its cost cap." },
      { at: "nav:/ops/bookings", title: "4 · Bookings, invoices and payables", body: "Search any booking, upload documents on a factory's behalf, follow invoices and what Eimsky owes forwarders." },
      isAdmin ? { at: "nav:/admin/lanes", title: "Admin · Lanes and sailings", body: "Lanes, co-load rates, expected bids, the fallback forwarder, and each week's sailings and vessels." } : null,
      isAdmin ? { at: "nav:/admin/companies", title: "Admin · Companies and users", body: "Approve new factories and forwarders, and invite Eimsky staff." } : null,
      isAdmin ? { at: "nav:/admin/settings", title: "Admin · Settings", body: "The fee per W/M, stowage, hold time, thresholds, HS code checks and document retention." } : null,
      { at: "help", title: "Help is always here", body: "Click this button on any page for a quick tour of that page." }
    ],
    bidder: [
      { title: "Welcome to the Eimsky bidder portal", body: "Eimsky fills full containers with many factories' cargo. You bid to carry the whole box, and the same account works in the Eimsky mobile app." },
      { at: "nav:/b/tenders", title: "Tenders", body: "Open tenders on your lanes, your bids and the containers you've won. Each bid is sealed: nobody sees anyone else's price. On a container you've won, record its milestones from CFS gate-in to ready for pickup." },
      { at: "nav:/b/profile", title: "Company profile", body: "Your details, the lanes you serve and your registration documents. New forwarders send their registration to Eimsky from here." },
      { at: "help", title: "Help is always here", body: "Click this button for a quick tour of the page you're on." }
    ],
    viewer: [
      { title: "Welcome to Eimsky insights", body: "Anonymised figures for the apparel sector: volumes pooled, container fill, all-in cost and cargo mix, by lane and HS code." },
      { title: "Privacy first", body: "Any figure based on fewer than three factories is hidden, so no single factory can be identified." },
      { at: "help", title: "Help is always here", body: "Click this button for a quick tour of the page you're on." }
    ]
  };

  var pages = {
    "factory/book": [
      { at: "book-lane", title: "Lane and sailing", body: "Choose where your cargo ships from and the sailing week. Weeks that are full or past their cut-off aren't offered." },
      { at: "book-cargo", title: "Your cargo", body: "One line per carton or roll size: HS code, how many, length × width × height in centimetres, and kg each. CBM is worked out for you. Press Enter to jump to the next box." },
      { at: "book-cat", title: "Container and category", body: "Some cargo needs a clean box or can't share with other cargo. If anything doesn't fit the rules, it's explained right here." },
      { at: "book-space", title: "Space and cost", body: "The space left in this week's container and your estimated cost. The final cost comes from forwarder bidding and never goes above this estimate." },
      { at: "book-btn", title: "Book", body: "Booking holds your space for 15 minutes. Confirm on the next screen to book it." }
    ],
    "factory/booking": [
      { at: "bk-track", title: "Where your cargo is", body: "Booked, FCL finalized, bids closed, awarded, invoiced. Each step also comes by email." },
      { at: "bk-docs", title: "Documents", body: "Upload these before the CFS cut-off. PDF, JPG or PNG. They're encrypted and shared only with the forwarder who wins your box." },
      { at: "bk-cost", title: "Your cost", body: "Your share of the winning bid plus the Eimsky fee, never above this estimate." },
      { opt: true, at: "shipment", title: "After the B/L", body: "Once a forwarder wins your box, they record each step here: CFS gate-in, departure, arrival in Colombo, CUSDEC/BOI clearance and ready for pickup. You get an email when the ship leaves, arrives and when your cargo can be collected." }
    ],
    "ops/pools": [
      { at: "pools-attention", title: "Needs attention", body: "What to act on now, most urgent first: tenders to award, plans about to lock, missing documents." },
      { at: "pools-table", title: "This week's pools", body: "Each sailing with its fill, CBM and plan-lock time. Click a row to see its container and options." },
      { at: "pools-decide", title: "Decide", body: "Own box, co-load everything, a smaller box plus co-load for the rest, or roll to next week. The cheapest per CBM is marked." }
    ],
    "ops/plan": [
      { at: "plan-sailings", title: "Pick a sailing", body: "Every sailing on this lane, with what's booked and the time to its CFS cut-off." },
      { at: "plan-steps", title: "Three steps", body: "Choose the container, sort out lots that don't fit, then finalize and open bidding. The current step is highlighted." },
      { at: "plan-rec", title: "The recommendation", body: "The container option with the best margin, and what booking it means. One click loads Container 1 exactly as drawn." },
      { at: "plan-options", title: "Compare containers", body: "Each option on this lane, filled in booking order. Click a row to see its load in 3D, what doesn't fit and why." },
      { at: "plan-bookings", title: "Bookings", body: "Every lot on this sailing. Lots that don't fit get a reason and a one-click Roll to next week. The shipper is asked first and their cost cap stays." },
      { at: "plan-finalize", title: "Finalize", body: "Choose the vessel and clear the checklist. Finalizing locks the bookings and sends a sealed tender to forwarders on this lane." },
      { at: "plan-settings", title: "Lane settings", body: "The container types you can book on this lane, their grade and all-in cost, the selling price and handling per W/M." }
    ],
    "bidder/tender": [
      { at: "bid-facts", title: "The container", body: "Size, volume, weight, cargo mix, the requested vessel and when bidding closes." },
      { at: "bid-form", title: "Your sealed bid", body: "One all-in price for the whole container, the vessel, and what your price includes. You can change it until bidding closes." }
    ],
    "ops/tender": [
      { at: "t-bids", title: "Sealed bids", body: "Bids are ranked. Compliant means all four cost items are included and the requested vessel is used." },
      { at: "t-award", title: "Award", body: "The lowest compliant bid is the automatic pick. Choosing another needs a reason and is blocked if any shipper would pay more than their cap." },
      { at: "t-split", title: "What each shipper pays", body: "The bid split by W/M, plus the fee: a preview of every invoice before you award." },
      { opt: true, at: "shipment", title: "Shipment after B/L", body: "After award, the winning forwarder records the five milestones. If they send one by email instead, record it here on their behalf. Steps go in order and every factory in the box is told." }
    ],
    "ops/booking": [
      { opt: true, at: "shipment", title: "Shipment after B/L", body: "Where this booking's container is after award: CFS gate-in, departure, arrival, CUSDEC/BOI and ready for pickup." }
    ],
    "bidder/award": [
      { opt: true, at: "shipment", title: "Record each milestone", body: "Mark each step as it happens, with the B/L, CUSDEC or receipt number if you have it. The shippers are notified straight away, so keep it up to date. The same works in the mobile app." }
    ]
  };

  var group = area === "ops" ? "ops" : area === "viewer" ? "viewer" : area === "bidder" ? "bidder" : "factory";

  // ---------- Engine ----------
  var ui, step, steps, key, onEnd;
  function el(tag, cls, html) { var e = document.createElement(tag); if (cls) e.className = cls; if (html != null) e.innerHTML = html; return e; }
  function esc(s) { return String(s).replace(/[&<>"]/g, function (c) { return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]; }); }
  function target(s) {
    if (!s.at) return null;
    var t = document.querySelector('[data-tour="' + s.at + '"]');
    if (!t) return null;
    var r = t.getBoundingClientRect();
    if (!r.width && !r.height) return null; // hidden (e.g. sidebar on a phone)
    return t;
  }
  function save(k) {
    if (seen.indexOf(k) < 0) seen.push(k);
    var csrf = document.querySelector('meta[name="csrf-token"]');
    var fd = new FormData(); fd.append("key", k);
    try { fetch("/tour/seen", { method: "POST", body: fd, headers: { "X-CSRF-Token": csrf ? csrf.content : "" }, credentials: "same-origin" }); } catch (e) {}
  }
  function close(done) {
    if (!ui) return;
    ui.root.remove(); ui = null;
    document.removeEventListener("keydown", keys, true);
    window.removeEventListener("resize", place);
    window.removeEventListener("scroll", place, true);
    if (key) save(key);
    var next = onEnd; onEnd = null;
    if (done && next) next();
  }
  function keys(e) {
    if (!ui) return;
    if (e.key === "Escape") { e.preventDefault(); close(false); }
    else if (e.key === "ArrowRight" || e.key === "Enter") { e.preventDefault(); go(step + 1); }
    else if (e.key === "ArrowLeft") { e.preventDefault(); go(step - 1); }
  }
  function place() {
    if (!ui) return;
    var s = steps[step], t = target(s), card = ui.card, hole = ui.hole;
    var vw = window.innerWidth, vh = window.innerHeight;
    if (!t) {
      hole.style.display = "none"; ui.shade.style.display = "block";
      card.style.left = Math.max(12, (vw - card.offsetWidth) / 2) + "px";
      card.style.top = Math.max(12, (vh - card.offsetHeight) / 2) + "px";
      return;
    }
    ui.shade.style.display = "none"; hole.style.display = "block";
    var r = t.getBoundingClientRect(), pad = 6;
    hole.style.left = (r.left - pad) + "px"; hole.style.top = (r.top - pad) + "px";
    hole.style.width = (r.width + pad * 2) + "px"; hole.style.height = (r.height + pad * 2) + "px";
    var cw = card.offsetWidth, ch = card.offsetHeight, gap = 14, left, top;
    if (r.right + gap + cw < vw - 8 && r.height < vh * .8 && r.width < vw * .45) { left = r.right + gap; top = r.top; }        // right of it
    else if (r.bottom + gap + ch < vh - 8) { left = r.left; top = r.bottom + gap; }                                              // below
    else if (r.top - gap - ch > 8) { left = r.left; top = r.top - gap - ch; }                                                    // above
    else { left = (vw - cw) / 2; top = vh - ch - 16; }                                                                         // bottom of the screen
    card.style.left = Math.min(Math.max(12, left), vw - cw - 12) + "px";
    card.style.top = Math.min(Math.max(12, top), vh - ch - 12) + "px";
  }
  function go(i) {
    if (!ui) return;
    if (i < 0) return;
    if (i >= steps.length) { close(true); return; }
    step = i;
    var s = steps[i], t = target(s);
    ui.card.innerHTML =
      '<div class="tour-count">' + (i + 1) + " of " + steps.length + "</div>" +
      "<h3>" + esc(s.title) + "</h3><p>" + esc(s.body) + "</p>" +
      '<div class="tour-foot"><button type="button" class="btn ghost sm" data-t="skip">' + (i === steps.length - 1 ? "Close" : "Skip tour") + "</button>" +
      '<span class="tour-dots">' + steps.map(function (_, j) { return '<i class="' + (j === i ? "on" : "") + '"></i>'; }).join("") + "</span>" +
      '<span class="row" style="gap:6px">' + (i > 0 ? '<button type="button" class="btn sm" data-t="back">Back</button>' : "") +
      '<button type="button" class="btn primary sm" data-t="next">' + (i === steps.length - 1 ? "Done" : "Next") + "</button></span></div>";
    if (t) {
      var r = t.getBoundingClientRect();
      if (r.top < 70 || r.bottom > window.innerHeight - 40) t.scrollIntoView({ block: r.height > window.innerHeight * .6 ? "start" : "center" });
    }
    requestAnimationFrame(place);
    var nb = ui.card.querySelector('[data-t="next"]'); if (nb) nb.focus();
  }
  function start(list, k, then) {
    // Optional steps point at things only some pages show (e.g. the shipment
    // timeline once a container is awarded); leave them out when absent.
    list = (list || []).filter(function (s) { return s && !(s.opt && !document.querySelector('[data-tour="' + s.at + '"]')); });
    if (!list.length) return false;
    if (ui) close(false);
    steps = list; key = k; onEnd = then || null;
    var root = el("div", "tour"), shade = el("div", "tour-shade"), hole = el("div", "tour-hole"), card = el("div", "tour-card");
    card.setAttribute("role", "dialog"); card.setAttribute("aria-live", "polite");
    root.appendChild(shade); root.appendChild(hole); root.appendChild(card);
    document.body.appendChild(root);
    ui = { root: root, shade: shade, hole: hole, card: card };
    card.addEventListener("click", function (e) {
      var b = e.target.closest("[data-t]"); if (!b) return;
      var a = b.getAttribute("data-t");
      if (a === "next") go(step + 1); else if (a === "back") go(step - 1); else close(false);
    });
    shade.addEventListener("click", function () { close(false); });
    document.addEventListener("keydown", keys, true);
    window.addEventListener("resize", place);
    window.addEventListener("scroll", place, true);
    go(0);
    return true;
  }
  function pageTour() { return pages[view]; }

  // "?" button: the page tour if there is one, else the welcome tour.
  document.addEventListener("click", function (e) {
    if (e.target.closest("[data-tour-start]")) {
      e.preventDefault();
      if (!start(pageTour(), "page:" + view)) start(welcome[group], "welcome");
    }
    var rs = e.target.closest("[data-tour-restart]");
    if (rs) {
      e.preventDefault();
      var m = rs.closest("details"); if (m) m.open = false;
      var csrf = document.querySelector('meta[name="csrf-token"]');
      try { fetch("/tour/reset", { method: "POST", headers: { "X-CSRF-Token": csrf ? csrf.content : "" }, credentials: "same-origin" }); } catch (x) {}
      seen = [];
      start(welcome[group], "welcome");
    }
  });

  // First visit: welcome, then (on later visits) each page's tour once.
  if (off()) return;
  setTimeout(function () {
    if (seen.indexOf("welcome") < 0) { start(welcome[group], "welcome"); return; }
    if (pageTour() && seen.indexOf("page:" + view) < 0) start(pageTour(), "page:" + view);
  }, 400);
})();
