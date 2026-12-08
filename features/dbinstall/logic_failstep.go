package dbinstall

import "strings"

// TestModeOn meldt of de testmodus aan staat: TEST_MODE is "1" of "true" (hoofdletterongevoelig, getrimd) of APP_ENV is "test".
// getenv is bv. os.Getenv; een nil getenv geeft false.
func TestModeOn(getenv func(string) string) bool {
	if getenv == nil {
		return false
	}
	tm := strings.ToLower(strings.TrimSpace(getenv("TEST_MODE")))
	env := strings.ToLower(strings.TrimSpace(getenv("APP_ENV")))
	return tm == "1" || tm == "true" || env == "test"
}

// ShouldForceFail: true als de testmodus aan staat (TestModeOn) EN DBINSTALL_FAIL_STEP (getrimd, niet leeg)
// gelijk is aan het volgnummer seq (1-gebaseerd, decimaal, bv. "3") OF aan name (hoofdletterongevoelig).
// Buiten testmodus of bij een lege of onbekende waarde altijd false. Pure functie: leest alleen via getenv.
func ShouldForceFail(getenv func(string) string, seq int, name string) bool {
	if !TestModeOn(getenv) {
		return false
	}
	v := strings.TrimSpace(getenv("DBINSTALL_FAIL_STEP"))
	if v == "" {
		return false
	}
	if v == strconvItoa(seq) {
		return true
	}
	return strings.EqualFold(v, name)
}
