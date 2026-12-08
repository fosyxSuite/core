package platform

import (
	"net/http"
	"strings"
)

// consoleScript haalt dt_token uit de adresbalk (hash én query) vóór de eerste weergave.
// Een niet-leeg token gaat naar sessionStorage; een lege waarde wordt genegeerd.
// history.replaceState vervangt de huidige geschiedenisvermelding, dus Terug/Vooruit
// toont de tokenhoudende URL niet opnieuw.
const consoleScript = `(function(){
var u=new URL(location.href),t=null,found=false;
var h=new URLSearchParams(u.hash.replace(/^#/,""));
if(h.has("dt_token")){found=true;t=h.get("dt_token");h.delete("dt_token");var hs=h.toString();u.hash=hs?"#"+hs:"";}
if(u.searchParams.has("dt_token")){found=true;if(!t){t=u.searchParams.get("dt_token");}u.searchParams.delete("dt_token");}
if(!found){return;}
if(t){try{sessionStorage.setItem("dt_token",t);}catch(e){}}
history.replaceState(null,"",u.pathname+u.search+u.hash);
})();`

const consolePage = `<!doctype html>
<html lang="nl">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="referrer" content="no-referrer">
<title>Fosyx Core</title>
<script>` + consoleScript + `</script>
<style>
body{font-family:system-ui,sans-serif;margin:0;padding:2rem;background:#fff;color:#1a1a1a;line-height:1.5}
main{max-width:40rem;margin:0 auto}
a{color:#0b4fa8}
a:focus-visible{outline:3px solid #0b4fa8;outline-offset:2px}
@media (prefers-color-scheme:dark){body{background:#12151a;color:#f2f4f7}a{color:#8ab8ff}a:focus-visible{outline-color:#8ab8ff}}
</style>
</head>
<body>
<main>
<h1>Fosyx Core</h1>
<p>De console draait. Het API-overzicht staat op <a href="/openapi.json">/openapi.json</a>.</p>
</main>
</body>
</html>
`

// wantsHTML zegt of de client een HTML-pagina vraagt (browser) in plaats van JSON.
func wantsHTML(accept string) bool {
	return strings.Contains(strings.ToLower(accept), "text/html")
}

// writeConsole schrijft de consolepagina zonder cache en zonder referrer.
func writeConsole(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	h.Add("Vary", "Accept")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(consolePage))
}
