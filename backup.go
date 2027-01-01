package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

const backupMagic = "BLOOM-NEXT\x00\x01"
const saltSize = 16
const headerSize = len(backupMagic) + saltSize
const maxBackup = maxState + headerSize + 28

func passOK(pass string) bool {
	return utf8.ValidString(pass) && utf8.RuneCountInString(strings.TrimSpace(pass)) >= 12 && len(pass) <= 256
}

func backupCipher(pass string, salt []byte) (cipher.AEAD, error) {
	key, err := pbkdf2.Key(sha256.New, pass, salt, 600000, 32)
	if err != nil {
		return nil, err
	}
	defer clear(key)
	block, e := aes.NewCipher(key)
	if e != nil {
		return nil, e
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func sealBackup(c catalog, pass string) ([]byte, error) {
	if !passOK(pass) {
		return nil, errState
	}
	data := c.snapshot()
	data.Resume = false
	content, err := json.Marshal(data)
	if err != nil || len(content) > maxState {
		return nil, errState
	}
	defer clear(content)
	header := make([]byte, headerSize)
	copy(header, backupMagic)
	salt := header[len(backupMagic):]
	rand.Read(salt)
	aead, err := backupCipher(pass, salt)
	if err != nil {
		return nil, err
	}
	return append(header, aead.Seal(nil, nil, content, header)...), nil
}

func openBackup(raw []byte, pass string) (catalog, error) {
	if !passOK(pass) || len(raw) <= headerSize+28 || len(raw) > maxBackup || !bytes.HasPrefix(raw, []byte(backupMagic)) {
		return catalog{}, errState
	}
	aead, err := backupCipher(pass, raw[len(backupMagic):headerSize])
	if err != nil {
		return catalog{}, errState
	}
	content, e := aead.Open(nil, nil, raw[headerSize:], raw[:headerSize])
	if e != nil {
		return catalog{}, errState
	}
	defer clear(content)
	c, e := decodeCatalog(content)
	if e != nil {
		return catalog{}, errState
	}
	// Never resume the saved connection or silently start periodic probes
	// against a different installation's endpoint.
	c.resume = false
	c.options.Auto = false
	c.schedule.Enabled = false
	return c, nil
}

type backupRequest struct {
	ConfirmRegion string `json:"confirmRegion,omitempty"`
	Password      string `json:"password"`
	File          []byte `json:"file,omitempty"`
	Confirm       bool   `json:"confirm,omitempty"`
}

func readBody(w http.ResponseWriter, r *http.Request, target any, limit int64) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	dec.DisallowUnknownFields()
	if dec.Decode(&target) != nil || target == nil || dec.Decode(new(any)) != io.EOF {
		reject(w, 400, "bad_request")
		return false
	}
	return true
}

func (d *dashboard) backupAction(w http.ResponseWriter, r *http.Request, action string) {
	if !d.backupLock.TryLock() {
		reject(w, 409, "backup_busy")
		return
	}
	defer d.backupLock.Unlock()
	// Slow router CPUs and large catalogs may exceed the ordinary API deadline.
	controller := http.NewResponseController(w)
	deadline := time.Now().Add(90 * time.Second)
	_ = controller.SetReadDeadline(deadline)
	_ = controller.SetWriteDeadline(deadline)
	if action == "migrate-preview" || action == "migrate" {
		d.legacyAction(w, r, action, deadline)
		return
	}
	var req backupRequest
	limit := int64(4096)
	if action != "backup" {
		limit = int64(4*((maxBackup+2)/3) + 4096)
	}
	if !readBody(w, r, &req, limit) {
		return
	}
	if action == "restore" && !req.Confirm {
		reject(w, 400, "bad_request")
		return
	}
	if !passOK(req.Password) {
		reject(w, 400, "backup_password")
		return
	}
	m := d.manager
	if action == "backup" {
		m.mu.Lock()
		c := m.book.clone()
		m.mu.Unlock()
		file, err := sealBackup(c, req.Password)
		if err != nil {
			reject(w, 409, "backup_failed")
			return
		}
		if !d.allowed(r, false) {
			reject(w, 401, "login_required")
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", `attachment; filename="Bloom-next.bloom"`)
		w.Write(file)
		return
	}
	c, err := openBackup(req.File, req.Password)
	if err != nil {
		reject(w, 409, "backup_invalid")
		return
	}
	if action == "restore-preview" {
		direct := 0
		for _, rule := range c.rules {
			if rule.Action == "direct" {
				direct++
			}
		}
		summary := object{"servers": len(c.servers), "sources": len(c.sources), "rules": len(c.rules), "direct": direct}
		if c.region != "" {
			summary["region"] = c.region
		}
		if len(c.vpnList) > 0 {
			summary["vpnList"] = len(c.vpnList)
		}
		reply(w, 200, summary)
		return
	}
	if c.region != req.ConfirmRegion {
		reject(w, 409, "confirm_region")
		return
	}
	d.restoreCatalog(w, r, c, deadline, false)
}

func (d *dashboard) restoreCatalog(w http.ResponseWriter, r *http.Request, c catalog, deadline time.Time, migrating bool) {
	m := d.manager
	// Exclude an in-flight subscription response from the previous catalog.
	if !m.feedLock.TryLock() {
		reject(w, 409, "feed_busy")
		return
	}
	defer m.feedLock.Unlock()
	m.mu.Lock()
	defer m.mu.Unlock()
	if !d.allowed(r, false) {
		reject(w, 401, "login_required")
		return
	}
	if r.Context().Err() != nil || m.closed || time.Now().After(deadline) {
		reject(w, 409, "backup_failed")
		return
	}
	m.refresh()
	if m.desired || m.child != nil || m.gate != nil && (m.gate.status().Guarded || m.gate.status().Pending) || m.guard != nil && (m.guard.active || m.guard.failed) {
		reject(w, 409, "restore_running")
		return
	}
	if m.store == nil {
		c.options.Restore = false
	}
	if migrating && !m.book.importable() {
		reject(w, 409, "migration_not_empty")
		return
	}
	if code := m.commit(r.Context(), c); code != "" {
		reject(w, 409, code)
		return
	}
	reply(w, 200, m.state())
}
