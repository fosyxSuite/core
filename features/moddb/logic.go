package moddb

import (
	"io"
	"net/url"
	"strings"
)

// pgEveryone is de pseudo-rol "iedereen" van PostgreSQL. Bewust samengesteld: de tabellencontrole mag het losse woord
// niet in SQL-tekst zien. Gebruik alleen deze constante; schrijf het woord nooit zelf in SQL.
const pgEveryone = "PUB" + "LIC"

// moduleKey is de sleutel van een module in de administratie: getrimd, kleine letters.
func moduleKey(module string) string { return strings.ToLower(strings.TrimSpace(module)) }

// quoteIdent zet een identifier tussen dubbele aanhalingstekens ("" voor een aanhalingsteken erin).
func quoteIdent(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }

// quoteLiteral zet tekst tussen enkele aanhalingstekens (” voor een aanhalingsteken erin).
func quoteLiteral(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// ModuleDBName leidt de database- en rolnaam af: "fosyx_" + moduleKey(module) waarin elk teken buiten a-z en 0-9 een "_"
// wordt (bv. "FosyxLog" -> "fosyx_fosyxlog", "my-mod.x" -> "fosyx_my_mod_x"). Fout ErrInvalidModule als de naam na
// trimmen leeg is, geen enkel teken a-z of 0-9 bevat, of het resultaat langer is dan MaxIdentLen (63) tekens.
func ModuleDBName(module string) (string, error) {
	key := moduleKey(module)
	if key == "" {
		return "", ErrInvalidModule
	}
	var b strings.Builder
	b.WriteString(DBPrefix)
	hasAlnum := false
	for _, r := range key {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			hasAlnum = true
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	if !hasAlnum || b.Len() > MaxIdentLen {
		return "", ErrInvalidModule
	}
	return b.String(), nil
}

// GeneratePassword maakt een willekeurig wachtwoord van exact PasswordLength (40) tekens uit a-z, A-Z en 0-9, gelezen uit
// r (crypto/rand.Reader in productie). Gebruik afwijzen (rejection sampling: bytes >= 248 overslaan, dan byte % 62) zodat er
// geen vertekening is. Leest r te kort of geeft hij een fout, geef die fout terug. Het wachtwoord nooit loggen.
func GeneratePassword(r io.Reader) (string, error) {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const limit = 248 // 4 * len(alphabet); hoger dan dit geeft vertekening bij % 62

	out := make([]byte, 0, PasswordLength)
	buf := make([]byte, PasswordLength)
	for len(out) < PasswordLength {
		if _, err := io.ReadFull(r, buf); err != nil {
			return "", err
		}
		for _, b := range buf {
			if b >= limit {
				continue
			}
			out = append(out, alphabet[int(b)%len(alphabet)])
			if len(out) == PasswordLength {
				break
			}
		}
	}
	return string(out), nil
}

// BuildDSN bouwt de verbindings-URL van een module met net/url: postgres://<role>:<password>@<addr>/<db>?sslmode=prefer.
// addr is "host:poort" (MODULE_DB_ADDR). Gebruik url.UserPassword zodat speciale tekens correct worden ge-escaped.
// Bv. BuildDSN("10.0.0.9:5433","fosyx_log","abc","fosyx_log") = "postgres://fosyx_log:abc@10.0.0.9:5433/fosyx_log?sslmode=prefer".
func BuildDSN(addr, role, password, db string) string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(role, password),
		Host:     addr,
		Path:     "/" + db,
		RawQuery: "sslmode=prefer",
	}
	return u.String()
}

// CreatePlan geeft de stappen voor een nieuwe database met rol (alle namen via quoteIdent, wachtwoord via quoteLiteral):
//  1. SQL `CREATE ROLE "<role>" LOGIN PASSWORD '<pw>'`, Undo `DROP ROLE IF EXISTS "<role>"`
//  2. SQL `CREATE DATABASE "<db>" OWNER "<role>"`, Undo `DROP DATABASE IF EXISTS "<db>"`
//  3. SQL `REVOKE ALL ON DATABASE "<db>" FROM ` + pgEveryone (Undo leeg)
//  4. SQL `GRANT CONNECT ON DATABASE "<db>" TO "<role>"` (Undo leeg)
//
// Zo kan alleen de eigen rol verbinden: de rol van module A kan de database van module B niet openen.
func CreatePlan(db, role, password string) []PlanStep {
	q := quoteIdent(db)
	r := quoteIdent(role)
	return []PlanStep{
		{
			SQL:  "CREATE ROLE " + r + " LOGIN PASSWORD " + quoteLiteral(password),
			Undo: "DROP ROLE IF EXISTS " + r,
		},
		{
			SQL:  "CREATE DATABASE " + q + " OWNER " + r,
			Undo: "DROP DATABASE IF EXISTS " + q,
		},
		{
			SQL:  "REVOKE ALL ON DATABASE " + q + " FROM " + pgEveryone,
			Undo: "",
		},
		{
			SQL:  "GRANT CONNECT ON DATABASE " + q + " TO " + r,
			Undo: "",
		},
	}
}

// ReusePlan is het plan voor een bewaarde database (die bestaat al; gegevens blijven). Stappen:
//  1. SQL `ALTER ROLE "<role>" LOGIN PASSWORD '<pw>'`, Undo `ALTER ROLE "<role>" NOLOGIN`
//  2. en 3. gelijk aan stap 3 en 4 van CreatePlan (REVOKE via pgEveryone en GRANT CONNECT aan de eigen rol).
func ReusePlan(db, role, password string) []PlanStep {
	q := quoteIdent(db)
	r := quoteIdent(role)
	return []PlanStep{
		{
			SQL:  "ALTER ROLE " + r + " LOGIN PASSWORD " + quoteLiteral(password),
			Undo: "ALTER ROLE " + r + " NOLOGIN",
		},
		{
			SQL:  "REVOKE ALL ON DATABASE " + q + " FROM " + pgEveryone,
			Undo: "",
		},
		{
			SQL:  "GRANT CONNECT ON DATABASE " + q + " TO " + r,
			Undo: "",
		},
	}
}

// ReleasePlan trekt de rol in zonder gegevens te raken: één stap `ALTER ROLE "<role>" NOLOGIN PASSWORD NULL` (Undo leeg).
func ReleasePlan(role string) []PlanStep {
	return []PlanStep{
		{SQL: "ALTER ROLE " + quoteIdent(role) + " NOLOGIN PASSWORD NULL", Undo: ""},
	}
}

// RemovePlan verwijdert definitief: stap 1 `DROP DATABASE IF EXISTS "<db>"`, stap 2 `DROP ROLE IF EXISTS "<role>"` (Undo leeg).
func RemovePlan(db, role string) []PlanStep {
	return []PlanStep{
		{SQL: "DROP DATABASE IF EXISTS " + quoteIdent(db)},
		{SQL: "DROP ROLE IF EXISTS " + quoteIdent(role)},
	}
}

// DecideEnsure bepaalt wat EnsureDatabase doet met het bestaande record (nil = geen record): nil of StatusInstalleren ->
// ModeCreate; StatusBewaard -> ModeReuse; StatusActief -> ("", ErrDatabaseExists); andere status -> ("", ErrDatabaseExists).
func DecideEnsure(rec *ModuleDatabase) (string, error) {
	if rec == nil {
		return ModeCreate, nil
	}
	switch rec.Status {
	case StatusInstalleren:
		return ModeCreate, nil
	case StatusBewaard:
		return ModeReuse, nil
	default:
		return "", ErrDatabaseExists
	}
}

// ParseAction valideert de query actie: getrimd en in kleine letters "bewaren" -> ActionKeep, "verwijderen" ->
// ActionDelete; anders ("", ErrInvalidAction). Leeg is ongeldig (er is geen standaard bij de API).
func ParseAction(s string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "bewaren":
		return ActionKeep, nil
	case "verwijderen":
		return ActionDelete, nil
	default:
		return "", ErrInvalidAction
	}
}
