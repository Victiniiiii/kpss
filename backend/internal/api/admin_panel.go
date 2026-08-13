package api

import (
	_ "embed"
	"html/template"
	"net/http"
)

//go:embed admin_panel.html
var adminPanelHTML string

func (s *Server) handleAdminPanel(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.New("admin").Parse(adminPanelHTML)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "şablon hatası")
		return
	}
	data := struct {
		DevMode bool
	}{
		DevMode: s.cfg.AdminDevMode,
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = tmpl.Execute(w, data)
}
