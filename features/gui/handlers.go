package gui

import (
	"embed"
	"html/template"
	"io/fs"
	"log"
	"net/http"

	"fosyx-platform/platform"
)

//go:embed templates/*.html static/*
var assets embed.FS

var tpl = template.Must(template.ParseFS(assets, "templates/*.html"))

type server struct {
	deps     platform.Deps
	jsonRoot http.Handler
}

// Mount koppelt de GUI-routes aan mux. jsonRoot krijgt GET / voor clients die JSON vragen (mag nil zijn).
// Elke paginaroute haalt eerst een token uit de query (noToken).
func Mount(mux *http.ServeMux, deps platform.Deps, jsonRoot http.Handler) {
	s := server{deps: deps, jsonRoot: jsonRoot}
	mux.HandleFunc("GET /{$}", s.noToken(s.root))
	mux.HandleFunc("GET "+LoginPath, s.noToken(s.login))
	mux.HandleFunc("GET "+PageModules.Path, s.noToken(s.modulesPage))
	mux.HandleFunc("POST /gui/sessie", s.startSession)
	mux.HandleFunc("GET /gui/sessie", s.sessionInfo)
	mux.HandleFunc("POST /gui/uitloggen", s.endSession)
	mux.HandleFunc("GET /gui/static/app.js", s.distFile("app.js", "text/javascript; charset=utf-8"))
	mux.HandleFunc("GET /gui/static/app.css", s.distFile("app.css", "text/css; charset=utf-8"))
	sub, err := fs.Sub(assets, "static")
	if err != nil {
		log.Printf("waarschuwing: GUI-bestanden niet beschikbaar: %v", err)
		return
	}
	mux.Handle("GET /gui/static/", http.StripPrefix("/gui/static/", http.FileServerFS(sub)))
}

// principal leest de sessie uit de cookie.
func (s server) principal(r *http.Request) (platform.Principal, bool) {
	c, err := r.Cookie(CookieName)
	if err != nil || c.Value == "" {
		return platform.Principal{}, false
	}
	return platform.LoadSession(r.Context(), s.deps.KV, c.Value)
}

func setCookie(w http.ResponseWriter, r *http.Request, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: CookieName, Value: value, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode,
		Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https", MaxAge: maxAge,
	})
}

func render(w http.ResponseWriter, status int, name string, d ShellData) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Frame-Options", "DENY")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'none'")
	w.WriteHeader(status)
	if err := tpl.ExecuteTemplate(w, name, d); err != nil {
		log.Printf("waarschuwing: GUI-template %s mislukt: %v", name, err)
	}
}

func shellData(p platform.Principal, def PageDef, page string) ShellData {
	return ShellData{
		Title: def.Title, Page: page, Username: p.Username, Initial: Initial(p.Username),
		Role: p.Role, Menu: MenuFor(p.Role, def.Path),
	}
}

func loginData() ShellData { return ShellData{Title: "Inloggen", Page: "login"} }

// page levert een beschermde pagina: 302 naar het inlogscherm, 403 of de pagina zelf.
func (s server) page(def PageDef, name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := s.principal(r)
		d := Decide(ok, p.Role, def)
		switch d.Status {
		case http.StatusFound:
			if _, err := r.Cookie(CookieName); err == nil {
				setCookie(w, r, "", -1) // ongeldige of verlopen sessie opruimen
			}
			w.Header().Set("Cache-Control", "no-store")
			http.Redirect(w, r, d.Redirect, http.StatusFound)
		case http.StatusForbidden:
			data := shellData(p, def, "verboden")
			data.Title = "Geen toegang"
			data.Message = "U heeft geen toegang tot deze pagina. Alleen beheerders mogen deze pagina zien."
			render(w, http.StatusForbidden, "shell", data)
		default:
			render(w, http.StatusOK, "shell", shellData(p, def, name))
		}
	}
}

// root: JSON voor API-clients, inlogscherm zonder sessie, anders de TypeScript-app.
func (s server) root(w http.ResponseWriter, r *http.Request) {
	if s.jsonRoot != nil && WantsJSON(r.Header.Get("Accept")) {
		s.jsonRoot.ServeHTTP(w, r)
		return
	}
	p, ok := s.principal(r)
	if !ok {
		render(w, http.StatusOK, "login", loginData())
		return
	}
	appPage(w, p)
}

// login toont het inlogscherm; wie al een geldige sessie heeft gaat naar de startpagina.
func (s server) login(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.principal(r); ok {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	render(w, http.StatusOK, "login", loginData())
}

// startSession zet de cookie als het Bearer-token een geldige sessie is.
func (s server) startSession(w http.ResponseWriter, r *http.Request) {
	token := platform.BearerToken(r.Header.Get("Authorization"))
	if _, ok := platform.LoadSession(r.Context(), s.deps.KV, token); !ok {
		platform.WriteLocalizedError(w, r, http.StatusUnauthorized, platform.CodeUnauthorized, nil)
		return
	}
	setCookie(w, r, token, 0)
	w.WriteHeader(http.StatusNoContent)
}

// endSession beëindigt de sessie server-side met het cookie-token (zelfde effect als
// POST /api/v1/auth/logout) en wist de cookie. Geen fout als de sessie al weg is.
func (s server) endSession(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(CookieName); err == nil && c.Value != "" && s.deps.KV != nil {
		_ = platform.DeleteSession(r.Context(), s.deps.KV, c.Value)
	}
	setCookie(w, r, "", -1)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}
