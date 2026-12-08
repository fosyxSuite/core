package sqlconsole

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"fosyx-platform/features/audit"
	"fosyx-platform/features/dbclusters"
)

// NormalizeLimit geeft het aantal rijen: n<=0 of n>DefaultLimit geeft DefaultLimit (1000); anders n.
func NormalizeLimit(n int) int {
	if n <= 0 || n > DefaultLimit {
		return DefaultLimit
	}
	return n
}

// NormalizeTimeout zet seconden om in een duur: sec<=0 geeft DefaultTimeout (30 s); meer dan MaxTimeout (300 s) geeft MaxTimeout.
func NormalizeTimeout(sec int) time.Duration {
	if sec <= 0 {
		return DefaultTimeout
	}
	if sec > int(MaxTimeout.Seconds()) {
		return MaxTimeout
	}
	return time.Duration(sec) * time.Second
}

// FormatCell maakt een databasewaarde JSON-vriendelijk: nil blijft nil; []byte wordt string; time.Time wordt een
// UTC RFC3339Nano-string; al het andere ongewijzigd.
func FormatCell(v any) any {
	switch x := v.(type) {
	case []byte:
		return string(x)
	case time.Time:
		return x.UTC().Format(time.RFC3339Nano)
	}
	return v
}

// ParseIdleTTL leest CONSOLE_IDLE_MINUTES: geheel getal 1..MaxIdleMinutes (240) geeft die minuten; leeg, ongeldig
// of <=0 geeft DefaultIdle (15 min); groter dan 240 geeft 240 minuten.
// Neem over uit referentie/fosyxdbm/features/sqlconsole/logic.go: ParseIdleTTL.
func ParseIdleTTL(raw string) time.Duration {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n <= 0 {
		return DefaultIdle
	}
	if n > MaxIdleMinutes {
		n = MaxIdleMinutes
	}
	return time.Duration(n) * time.Minute
}

// StripSQLComments haalt "-- tot einde regel" en "/* ... */" weg (elk vervangen door één spatie), maar NIET binnen
// enkele-quote-strings ('...' met ” als escape). Het resultaat is met strings.TrimSpace afgekapt.
// Neem over uit referentie/fosyxdbm/features/sqlconsole/logic.go: StripSQLComments (met hasSemicolonOutsideString).
func StripSQLComments(sql string) string {
	var b strings.Builder
	inString := false
	inBlockComment := false
	inLineComment := false
	i := 0
	for i < len(sql) {
		c := sql[i]
		if inBlockComment {
			if c == '*' && i+1 < len(sql) && sql[i+1] == '/' {
				inBlockComment = false
				b.WriteByte(' ')
				i += 2
				continue
			}
			i++
			continue
		}
		if inLineComment {
			if c == '\n' {
				inLineComment = false
				b.WriteByte(' ')
			}
			i++
			continue
		}
		if inString {
			if c == '\'' {
				if i+1 < len(sql) && sql[i+1] == '\'' {
					b.WriteString("''")
					i += 2
					continue
				}
				inString = false
			}
			b.WriteByte(c)
			i++
			continue
		}
		if c == '\'' {
			inString = true
			b.WriteByte(c)
			i++
			continue
		}
		if c == '-' && i+1 < len(sql) && sql[i+1] == '-' {
			inLineComment = true
			i += 2
			continue
		}
		if c == '/' && i+1 < len(sql) && sql[i+1] == '*' {
			inBlockComment = true
			i += 2
			continue
		}
		b.WriteByte(c)
		i++
	}
	return strings.TrimSpace(b.String())
}

// IsReadOnlySQL zegt of sql een leesstatement lijkt: na StripSQLComments (en weglaten van afsluitende ';' en spaties) staat
// er buiten enkele-quote-strings geen ';' meer in (één statement) en het eerste woord (hoofdletterongevoelig) is SELECT,
// WITH, SHOW, EXPLAIN, VALUES of TABLE. Leeg geeft false. De pgx-uitvoerder gebruikt dit om te kiezen tussen Query en Exec
// en voor één nieuwe poging bij een verbindingsfout.
// Neem over uit referentie/fosyxdbm/features/sqlconsole/logic.go: IsReadOnlySQL.
func IsReadOnlySQL(sql string) bool {
	s := StripSQLComments(sql)
	s = strings.TrimSpace(strings.TrimRight(s, "; \t\r\n"))
	if s == "" {
		return false
	}
	inString := false
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '\'':
			inString = !inString
		case s[i] == ';' && !inString:
			return false
		}
	}
	end := 0
	for end < len(s) {
		c := s[end]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			end++
			continue
		}
		break
	}
	switch strings.ToUpper(s[:end]) {
	case "SELECT", "WITH", "SHOW", "EXPLAIN", "VALUES", "TABLE":
		return true
	}
	return false
}

// ValidateSQL geeft ErrInvalidSQL als sql na TrimSpace leeg is of langer dan MaxSQLLen tekens (runes) is; anders nil.
func ValidateSQL(sql string) error {
	trimmed := strings.TrimSpace(sql)
	if trimmed == "" {
		return ErrInvalidSQL
	}
	if utf8.RuneCountInString(trimmed) > MaxSQLLen {
		return ErrInvalidSQL
	}
	return nil
}

// CheckConsoleTarget controleert database en gebruiker: beide moeten ^[A-Za-z_][A-Za-z0-9_]{0,62}$ zijn (anders
// ErrInvalidTarget) en user moet clusterUser of AdminUser zijn (anders ErrInvalidTarget).
func CheckConsoleTarget(db, user, clusterUser string) error {
	pattern := `^[A-Za-z_][A-Za-z0-9_]{0,62}$`
	okDB, _ := regexp.MatchString(pattern, db)
	okUser, _ := regexp.MatchString(pattern, user)
	if !okDB || !okUser {
		return ErrInvalidTarget
	}
	if user != clusterUser && user != AdminUser {
		return ErrInvalidTarget
	}
	return nil
}

// BuildDSN bouwt "postgres://user[:wachtwoord]@h1,h2,h3/db?sslmode=disable&connect_timeout=5" met alle hosts (elk
// "ip:poort") kommagescheiden voor failover. Userinfo: url.UserPassword(user, password).String(); bij een leeg wachtwoord
// url.User(user).String() (geen ':').
func BuildDSN(hosts []string, user, password, db string) string {
	var userinfo string
	if password == "" {
		userinfo = url.User(user).String()
	} else {
		userinfo = url.UserPassword(user, password).String()
	}
	return fmt.Sprintf("postgres://%s@%s/%s?sslmode=disable&connect_timeout=5", userinfo, strings.Join(hosts, ","), db)
}

// HostsOf geeft "ip:5433" (dbclusters.YSQLPort) per node, gesorteerd op Seq, zonder nodes met een leeg IP; een
// CIDR-achtervoegsel ("/24") wordt weggehaald. Nooit nil. De invoer wordt niet gewijzigd.
func HostsOf(nodes []dbclusters.Node) []string {
	cp := make([]dbclusters.Node, len(nodes))
	copy(cp, nodes)
	sort.SliceStable(cp, func(i, j int) bool { return cp[i].Seq < cp[j].Seq })
	hosts := make([]string, 0, len(cp))
	for _, n := range cp {
		ip := strings.TrimSpace(n.IP)
		if idx := strings.Index(ip, "/"); idx != -1 {
			ip = ip[:idx]
		}
		if ip == "" {
			continue
		}
		hosts = append(hosts, ip+":"+strconv.Itoa(dbclusters.YSQLPort))
	}
	return hosts
}

// RedactSecret vervangt elk voorkomen van secret door "***", ook de vormen url.QueryEscape(secret) en
// url.PathEscape(secret). Leeg secret: msg ongewijzigd.
// Neem over uit referentie/fosyxdbm/features/sqlconsole/logic.go: RedactSecret.
func RedactSecret(msg, secret string) string {
	if secret == "" {
		return msg
	}
	res := strings.ReplaceAll(msg, secret, "***")
	escapedQuery := url.QueryEscape(secret)
	if escapedQuery != secret {
		res = strings.ReplaceAll(res, escapedQuery, "***")
	}
	escapedPath := url.PathEscape(secret)
	if escapedPath != secret && escapedPath != escapedQuery {
		res = strings.ReplaceAll(res, escapedPath, "***")
	}
	return res
}

// BuildResult maakt een succesvol QueryResult: Status StatusOK, Columns en Rows nooit nil, DurationMS = elapsed in
// milliseconden. Meer dan limit rijen: Rows afgekapt tot limit, Truncated=true en Message "Result truncated to <limit> rows".
// Geen kolommen (schrijfopdracht) en niet afgekapt: Message "<Affected> rows affected". RowCount = len(Rows).
// Neem over uit referentie/fosyxdbm/features/sqlconsole/logic.go: BuildResult.
func BuildResult(raw RawResult, limit int, elapsed time.Duration) QueryResult {
	res := QueryResult{Status: StatusOK, Columns: raw.Columns, Rows: raw.Rows, DurationMS: elapsed.Milliseconds()}
	if res.Columns == nil {
		res.Columns = []string{}
	}
	if res.Rows == nil {
		res.Rows = [][]any{}
	}
	if len(res.Rows) > limit {
		res.Rows = res.Rows[:limit]
		res.Truncated = true
		res.Message = fmt.Sprintf("Result truncated to %d rows", limit)
	} else if len(res.Columns) == 0 {
		res.Message = fmt.Sprintf("%d rows affected", raw.Affected)
	}
	res.RowCount = len(res.Rows)
	return res
}

// ErrorResult maakt een QueryResult met Status StatusError (Columns en Rows lege niet-nil slices, DurationMS = elapsed ms).
// Een time-out (errors.Is context.DeadlineExceeded, of de tekst bevat "context deadline exceeded" of "canceling statement"):
// Error "query cancelled: time limit of <seconden> seconds exceeded". Anders Error = RedactSecret(err.Error(), secret).
// Neem over uit referentie/fosyxdbm/features/sqlconsole/logic.go: ErrorResult.
func ErrorResult(err error, timeout time.Duration, secret string, elapsed time.Duration) QueryResult {
	res := QueryResult{Status: StatusError, Columns: []string{}, Rows: [][]any{}, DurationMS: elapsed.Milliseconds()}
	msg := err.Error()
	if errors.Is(err, context.DeadlineExceeded) || strings.Contains(msg, "context deadline exceeded") ||
		strings.Contains(msg, "canceling statement") {
		res.Error = fmt.Sprintf("query cancelled: time limit of %d seconds exceeded", int(timeout.Seconds()))
	} else {
		res.Error = RedactSecret(msg, secret)
	}
	return res
}

// PageHistory geeft een pagina geschiedenis, nieuwste eerst. items staan op ID OPLOPEND. limit<=0 geeft DefaultPage (50),
// meer dan MaxPage (200) geeft 200. Draai de volgorde om (aflopend op ID); is after > 0, sla dan items over met ID >= after.
// Neem hoogstens limit items (HistoryItem: ID, Database, User=DBUser, SQL=SQLText, Status, Rows, DurationMS, CreatedAt).
// Next = ID van het laatste item (strconv.FormatInt) als er nog meer waren, anders "". Items is nooit nil.
// Neem over uit referentie/fosyxdbm/features/sqlconsole/logic.go: PageHistory; pas aan aan int64-ID's.
func PageHistory(items []ConsoleHistory, after int64, limit int) HistoryPage {
	if limit <= 0 {
		limit = DefaultPage
	}
	if limit > MaxPage {
		limit = MaxPage
	}
	page := HistoryPage{Items: []HistoryItem{}}
	for i := len(items) - 1; i >= 0; i-- {
		h := items[i]
		if after > 0 && h.ID >= after {
			continue
		}
		if len(page.Items) == limit {
			page.Next = strconv.FormatInt(page.Items[len(page.Items)-1].ID, 10)
			break
		}
		page.Items = append(page.Items, HistoryItem{
			ID:         h.ID,
			Database:   h.Database,
			User:       h.DBUser,
			SQL:        h.SQLText,
			Status:     h.Status,
			Rows:       h.Rows,
			DurationMS: h.DurationMS,
			CreatedAt:  h.CreatedAt,
		})
	}
	return page
}

// NewHistoryEntry maakt de geschiedenisregel (ID blijft 0; de opslag zet hem): TenantID, UserID, ClusterID, Database,
// DBUser uit info, SQLText = sql afgekapt tot MaxHistorySQL tekens (runes) NA MaskSQLSecrets(sql, info.Secret), Status = res.Status,
// Rows = res.RowCount, DurationMS = int(res.DurationMS), CreatedAt = now.
func NewHistoryEntry(info SessionInfo, sql string, res QueryResult, now time.Time) ConsoleHistory {
	return ConsoleHistory{
		TenantID:   info.TenantID,
		UserID:     info.UserID,
		ClusterID:  info.ClusterID,
		Database:   info.Database,
		DBUser:     info.DBUser,
		SQLText:    firstRunes(MaskSQLSecrets(sql, info.Secret), MaxHistorySQL),
		Status:     res.Status,
		Rows:       res.RowCount,
		DurationMS: int(res.DurationMS),
		CreatedAt:  now,
	}
}

// firstRunes geeft de eerste n tekens (runes) van s.
func firstRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

// MaskSQLSecrets verbergt geheimen in SQL-tekst: (1) elk voorkomen van secret (indien niet leeg) wordt "***"; (2) in
// "PASSWORD '...'" en "PASSWORD = '...'" (hoofdletterongevoelig, ook "ENCRYPTED PASSWORD") wordt de letterlijke tekst tussen de
// enkele quotes vervangen door ***, bv. "CREATE ROLE a PASSWORD 'x1'" wordt "CREATE ROLE a PASSWORD '***'". Doe de rest niet aan.
func MaskSQLSecrets(sql, secret string) string {
	if secret != "" {
		sql = strings.ReplaceAll(sql, secret, "***")
	}
	re := regexp.MustCompile(`(?i)(\bPASSWORD\s*=?\s*')(?:[^']|'')*'`)
	return re.ReplaceAllString(sql, "${1}***'")
}

// BuildAuditInput maakt de auditregel voor een consoleactie. Action = action; Entity = "cluster"; EntityID = ClusterID als
// decimale tekst; Detail = JSON-object (encoding/json) met de sleutels cluster_id (getal), database, user (= info.DBUser),
// status (res.Status), rows (res.RowCount), duration_ms (res.DurationMS) en, alleen als sql na TrimSpace niet leeg is,
// sql = MaskSQLSecrets(sql, info.Secret) afgekapt tot MaxAuditSQL (1000) tekens (runes). Nooit het wachtwoord, nooit res.Error.
// Voor open en sluiten is sql leeg en res.Status StatusOK.
func BuildAuditInput(action string, info SessionInfo, sql string, res QueryResult) audit.AuditEventInput {
	detail := map[string]any{
		"cluster_id":  info.ClusterID,
		"database":    info.Database,
		"user":        info.DBUser,
		"status":      res.Status,
		"rows":        res.RowCount,
		"duration_ms": res.DurationMS,
	}
	if strings.TrimSpace(sql) != "" {
		detail["sql"] = firstRunes(MaskSQLSecrets(sql, info.Secret), MaxAuditSQL)
	}
	b, _ := json.Marshal(detail)
	return audit.AuditEventInput{
		Action:   action,
		Entity:   "cluster",
		EntityID: strconv.FormatInt(info.ClusterID, 10),
		Detail:   string(b),
	}
}
