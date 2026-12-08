package gui

import (
	"net/http"
	"net/url"

	"fosyx-platform/platform"
)

// tokenKeys zijn de queryparameters waarmee een token in een URL kan komen.
var tokenKeys = []string{"token", "dt_token"}

// SplitToken haalt token en dt_token uit een ruwe querystring. Geeft het eerste niet-lege token,
// de rest van de query zonder die sleutels (leeg als er niets overblijft) en found=true als een van
// de sleutels voorkwam (ook met lege waarde). Een onleesbare query geeft found=false.
func SplitToken(rawQuery string) (token, rest string, found bool) {
	v, err := url.ParseQuery(rawQuery)
	if err != nil {
		return "", rawQuery, false
	}
	for _, k := range tokenKeys {
		vals, ok := v[k]
		if !ok {
			continue
		}
		found = true
		for _, val := range vals {
			if token == "" {
				token = val
			}
		}
		v.Del(k)
	}
	if !found {
		return "", rawQuery, false
	}
	return token, v.Encode(), true
}

// noToken haalt een token uit de query van een GUI-pagina: een geldig token wordt de HttpOnly-cookie,
// een ongeldig token geeft geen sessie; in beide gevallen volgt een 302 naar dezelfde pagina zonder token.
func (s server) noToken(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, rest, found := SplitToken(r.URL.RawQuery)
		if !found {
			next(w, r)
			return
		}
		if token != "" {
			if _, ok := platform.LoadSession(r.Context(), s.deps.KV, token); ok {
				setCookie(w, r, token, 0)
			}
		}
		target := r.URL.Path
		if rest != "" {
			target += "?" + rest
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		http.Redirect(w, r, target, http.StatusFound)
	}
}
