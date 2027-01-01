package main

import "net/http"

func (d *dashboard) updateAction(w http.ResponseWriter, r *http.Request, action string) {
	u := d.manager.updates
	if u == nil {
		reject(w, 409, "update_unavailable")
		return
	}
	var input struct {
		Enabled *bool  `json:"enabled"`
		Version string `json:"version"`
		Confirm bool   `json:"confirm"`
	}
	if !readBody(w, r, &input, 1024) {
		return
	}
	if !d.allowed(r, false) {
		reject(w, 401, "login_required")
		return
	}
	var code string
	switch action {
	case "check-update":
		code = u.refresh(r.Context(), false)
	case "auto-update":
		if input.Enabled == nil || *input.Enabled && !input.Confirm {
			reject(w, 400, "bad_request")
			return
		}
		code = u.enable(*input.Enabled)
	case "update":
		if !input.Confirm || input.Version == "" {
			reject(w, 400, "bad_request")
			return
		}
		code = u.install(input.Version)
	}
	if code != "" {
		reject(w, 409, code)
		return
	}
	reply(w, 200, u.state())
}
