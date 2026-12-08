package huisstijl

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed brand/*.svg
var brandFS embed.FS

//go:embed fosyx-components.css
var componentsCSS []byte

// brandFiles koppelt een URL-naam onder /assets/ aan een bestand in brand/.
var brandFiles = map[string]string{
	"logo.svg":       "brand/fosyx-logo-color.svg",
	"logo-white.svg": "brand/fosyx-logo-white.svg",
	"logo-black.svg": "brand/fosyx-logo-black.svg",
	"menu-icons.svg": "brand/menu-icons.svg",
	"favicon.svg":    "brand/favicon.svg",
}

const svgType = "image/svg+xml"

// mountBrand serveert het logo, de menu-iconen, de app-iconen (/assets/app-icons/{functie}.svg)
// en de componentstijlen (/assets/fosyx-components.css) vanaf dezelfde origin.
func mountBrand(mux *http.ServeMux) {
	for name, file := range brandFiles {
		data, err := fs.ReadFile(brandFS, file)
		if err != nil {
			continue
		}
		mux.HandleFunc("GET /assets/"+name, serveBytes(svgType, data))
	}
	mux.HandleFunc("GET /assets/fosyx-components.css", serveBytes("text/css; charset=utf-8", componentsCSS))
	mux.HandleFunc("GET /assets/app-icons/{file}", serveAppIcon)
}

// serveAppIcon geeft het app-icoon voor "CRM.svg"; een ongeldige functienaam geeft 404.
func serveAppIcon(w http.ResponseWriter, r *http.Request) {
	function, ok := strings.CutSuffix(r.PathValue("file"), ".svg")
	if !ok {
		http.NotFound(w, r)
		return
	}
	svg, err := AppIconSVG(function)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	serveBytes(svgType, []byte(svg))(w, r)
}
