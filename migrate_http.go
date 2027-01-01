package main

import (
	"crypto/sha256"
	"net/http"
	"time"
)

// The review ticket is valid for one file, one bypass choice and one session.
// The dashboard retains neither the export nor its raw credentials.
type legacyReview struct {
	Ticket  string
	Digest  [32]byte
	Session [32]byte
	Direct  bool
	Until   time.Time
}

func (c catalog) importable() bool {
	return len(c.servers) == 0 && len(c.sources) == 0 && len(c.rules) == 0 && len(c.vpnList) == 0 && c.region == "" && !c.resume && c.resolver == "" && c.dns.empty() && !c.blockQUIC
}

func (d *dashboard) legacyAction(w http.ResponseWriter, r *http.Request, action string, deadline time.Time) {
	var req struct {
		File          []byte `json:"file"`
		Direct        bool   `json:"direct"`
		Confirm       bool   `json:"confirm"`
		AcceptPartial bool   `json:"acceptPartial"`
		Ticket        string `json:"ticket"`
	}
	if !readBody(w, r, &req, 4*((maxState+2)/3)+4096) {
		return
	}
	defer clear(req.File)
	if !d.allowed(r, false) {
		reject(w, 401, "login_required")
		return
	}
	m := d.manager
	m.mu.Lock()
	empty := m.book.importable()
	m.mu.Unlock()
	if !empty {
		reject(w, 409, "migration_not_empty")
		return
	}
	hash := sha256.Sum256(req.File)
	session := sha256.Sum256([]byte(r.Header.Get("Authorization")))
	last := d.review
	d.review = legacyReview{}
	if action == "migrate" && (!req.Confirm || req.Ticket == "" || req.Ticket != last.Ticket || last.Digest != hash || last.Session != session || last.Direct != req.Direct || time.Now().After(last.Until)) {
		reject(w, 409, "migration_review")
		return
	}
	var legacy legacyFiles
	if legacy.decodeExport(req.File) != nil {
		reject(w, 400, "migration_invalid")
		return
	}
	book, report, err := legacy.convert(nil, req.Direct)
	if err != nil {
		reply(w, 409, object{"error": "migration_unsupported", "reasons": report.Reasons})
		return
	}
	if action == "migrate-preview" {
		d.review = legacyReview{Ticket: token(), Digest: hash, Session: session, Direct: req.Direct, Until: time.Now().Add(10 * time.Minute)}
		var direct []string
		for _, rule := range book.rules {
			if rule.Action == "direct" {
				direct = append(direct, rule.Target)
			}
		}
		reply(w, 200, object{"summary": report, "partial": report.partial(), "ticket": d.review.Ticket, "directTargets": direct, "dns": book.dns, "blockQUIC": book.blockQUIC})
		return
	}
	if report.partial() && !req.AcceptPartial {
		reject(w, 409, "migration_review")
		return
	}
	d.restoreCatalog(w, r, book, deadline, true)
}
