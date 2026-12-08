package gui

import (
	"io/fs"
	"net/http"

	"fosyx-platform/platform"
	"fosyx-platform/web"
)

// SessionInfo is het antwoord van GET /gui/sessie: wat de TypeScript-app nodig heeft.
type SessionInfo struct {
	Token    string `json:"token"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

// sessionInfo geeft de sessie van de cookie aan de app (zelfde origin, no-store), of 401.
func (s server) sessionInfo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	p, ok := s.principal(r)
	if !ok {
		platform.WriteLocalizedError(w, r, http.StatusUnauthorized, platform.CodeUnauthorized, nil)
		return
	}
	c, _ := r.Cookie(CookieName)
	platform.WriteJSON(w, http.StatusOK, SessionInfo{Token: c.Value, Username: p.Username, Role: p.Role})
}

// distFile serveert een gebundeld bestand uit web/dist, alleen met sessie (anders 302 naar /login).
func (s server) distFile(name, contentType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.principal(r); !ok {
			w.Header().Set("Cache-Control", "no-store")
			http.Redirect(w, r, LoginPath, http.StatusFound)
			return
		}
		b, err := fs.ReadFile(web.FS, "dist/"+name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = w.Write(b)
	}
}

// appPage levert de lege app-pagina (alleen het script) aan elke ingelogde gebruiker.
func appPage(w http.ResponseWriter, p platform.Principal) {
	render(w, http.StatusOK, "app", ShellData{Title: "Start", Page: "app", Username: p.Username, Role: p.Role})
}

// modulesPage stuurt een admin naar de app-route #/modules; anderen krijgen de gewone beslissing (302 of 403).
func (s server) modulesPage(w http.ResponseWriter, r *http.Request) {
	p, ok := s.principal(r)
	if ok && Decide(true, p.Role, PageModules).Status == http.StatusOK {
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, "/#/modules", http.StatusFound)
		return
	}
	s.page(PageModules, "modules")(w, r)
}
