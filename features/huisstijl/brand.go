package huisstijl

import (
	"fmt"
	"regexp"
	"strings"
)

// markPath is het beeldmerk (afgeronde vierkant met uitgesneden F) op een raster van 96 x 96.
// Het is identiek in de logo's, de favicon en elk app-icoon.
const markPath = "M22 0H74A22 22 0 0 1 96 22V74A22 22 0 0 1 74 96H22A22 22 0 0 1 0 74V22A22 22 0 0 1 22 0Z M30 22H68V36H44V42H58V54H44V74H30Z"

// appIconTemplate is het vaste patroon voor app-iconen: tegel in primaire kleur, wit beeldmerk, naam als titel.
// Alleen {{NAME}} verschilt per app.
const appIconTemplate = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 128 128" width="128" height="128" role="img" aria-labelledby="fosyx-app-title"><title id="fosyx-app-title">{{NAME}}</title><rect width="128" height="128" rx="28" fill="#5928A2"/><path transform="translate(16 16)" fill="#FFFFFF" fill-rule="evenodd" d="` + markPath + `"/></svg>`

var appFunctionPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]{0,19}$`)

// AppName geeft de appnaam "Fosyx" + functie, bijvoorbeeld "FosyxCRM".
func AppName(function string) (string, error) {
	if !appFunctionPattern.MatchString(function) {
		return "", fmt.Errorf("ongeldige functienaam %q: gebruik 1-20 letters of cijfers, beginnend met een letter", function)
	}
	return "Fosyx" + function, nil
}

// AppIconSVG vult het app-icoonsjabloon in voor de gegeven functie (bijv. "Core", "CRM").
func AppIconSVG(function string) (string, error) {
	name, err := AppName(function)
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(appIconTemplate, "{{NAME}}", name), nil
}
