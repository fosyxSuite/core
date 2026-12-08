package gateway

import (
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// ValidateAppInput controleert de invoer en geeft per ongeldig veld een uitleg (leeg = geldig).
// Eerst strings.TrimSpace op alle drie de velden. Sleutels: "name", "upstream", "version".
//   - name: verplicht; alleen a-z, 0-9 en '-'; 1 tot 40 tekens. Fout bv.
//     "must contain only lowercase letters, digits and hyphens (1-40 characters)".
//   - upstream: verplicht; ParseUpstream moet slagen; zet de foutmelding van ParseUpstream in de map.
//   - version: leeg is toegestaan (wordt "v1"); anders "v" gevolgd door minstens één cijfer, verder niets
//     ("must look like v1, v2, ..."). Meerdere fouten tegelijk worden allemaal gemeld.
func ValidateAppInput(in AppInput) map[string]string {
	errs := map[string]string{}
	name := strings.TrimSpace(in.Name)
	upstream := strings.TrimSpace(in.Upstream)
	version := strings.TrimSpace(in.Version)

	okName := len(name) >= 1 && len(name) <= 40
	if okName {
		for _, r := range name {
			if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-') {
				okName = false
				break
			}
		}
	}
	if !okName {
		errs["name"] = "must contain only lowercase letters, digits and hyphens (1-40 characters)"
	}

	if upstream == "" {
		errs["upstream"] = "is required"
	} else if _, err := ParseUpstream(upstream); err != nil {
		errs["upstream"] = err.Error()
	}

	if version != "" {
		ok := len(version) >= 2 && version[0] == 'v'
		if ok {
			for _, r := range version[1:] {
				if r < '0' || r > '9' {
					ok = false
					break
				}
			}
		}
		if !ok {
			errs["version"] = "must look like v1, v2, ..."
		}
	}
	return errs
}

// NormalizeApp maakt van de invoer een App: spaties van alle velden weg, een trailing '/' van de upstream weg
// ("http://id:8080/" -> "http://id:8080"), lege version wordt DefaultVersion ("v1"). Verandert verder niets
// (geen lowercase: validatie wijst hoofdletters af).
func NormalizeApp(in AppInput) App {
	name := strings.TrimSpace(in.Name)
	upstream := strings.TrimSpace(in.Upstream)
	upstream = strings.TrimSuffix(upstream, "/")
	version := strings.TrimSpace(in.Version)
	if version == "" {
		version = DefaultVersion
	}
	return App{Name: name, Upstream: upstream, Version: version}
}

// ParseUpstream haalt schema, host en poort uit een upstream-URL (gebruik net/url). Regels: schema http of https;
// host verplicht (u.Hostname()); poort uit de URL, anders 80 (http) of 443 (https); geen pad behalve "" of "/";
// geen query, fragment of gebruikersnaam. Fouten (error-tekst in het Engels, kort): "must be an http:// or https:// URL
// with a host", "must not contain a path", "port must be between 1 and 65535" enz. Voorbeeld:
// "http://id:8080" -> {http, id, 8080}; "https://api.example.com" -> {https, api.example.com, 443}.
func ParseUpstream(raw string) (UpstreamTarget, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return UpstreamTarget{}, errors.New("must be an http:// or https:// URL with a host")
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return UpstreamTarget{}, errors.New("must be an http:// or https:// URL with a host")
	}
	if u.User != nil {
		return UpstreamTarget{}, errors.New("must not contain a username")
	}
	if u.Path != "" && u.Path != "/" {
		return UpstreamTarget{}, errors.New("must not contain a path")
	}
	if u.RawQuery != "" || u.ForceQuery {
		return UpstreamTarget{}, errors.New("must not contain a query")
	}
	if u.Fragment != "" {
		return UpstreamTarget{}, errors.New("must not contain a fragment")
	}
	port := 80
	if u.Scheme == "https" {
		port = 443
	}
	if p := u.Port(); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return UpstreamTarget{}, errors.New("port must be between 1 and 65535")
		}
		port = n
	}
	return UpstreamTarget{Scheme: u.Scheme, Host: u.Hostname(), Port: port}, nil
}

// AddApp voegt app toe aan apps en geeft een nieuwe lijst gesorteerd op Name. Bestaat de naam al:
// return nil, fmt.Errorf("%w: %s", ErrConflict, app.Name). De invoerslice wordt niet gewijzigd.
func AddApp(apps []App, app App) ([]App, error) {
	for _, a := range apps {
		if a.Name == app.Name {
			return nil, fmt.Errorf("%w: %s", ErrConflict, app.Name)
		}
	}
	out := make([]App, 0, len(apps)+1)
	out = append(out, apps...)
	out = append(out, app)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// RemoveApp verwijdert de app met die naam; geeft de nieuwe lijst (niet-nil, volgorde gelijk) en of hij bestond.
// De invoerslice wordt niet gewijzigd.
func RemoveApp(apps []App, name string) ([]App, bool) {
	out := make([]App, 0, len(apps))
	found := false
	for _, a := range apps {
		if a.Name == name {
			found = true
			continue
		}
		out = append(out, a)
	}
	return out, found
}

// RouteID is de unieke route-id van een app: "app-" + naam.
func RouteID(a App) string { return "app-" + a.Name }

// RoutePrefix is het pad van een app: "/" + Name + "/" + Version (lege Version telt als "v1"), bv. "/id/v1".
func RoutePrefix(a App) string {
	v := a.Version
	if v == "" {
		v = DefaultVersion
	}
	return "/" + a.Name + "/" + v
}

// RenderRoute geeft de YAML-tekst van één route, ingesprongen onder "routes:" (lijstitem op 2 spaties), eindigend
// op "\n". Een fout van ParseUpstream wordt teruggegeven. Opties: lege ClientID -> DefaultClientID, RateCount <= 0 ->
// 100, RateWindow <= 0 -> 60.
func RenderRoute(a App, opts ConfigOptions) (string, error) {
	t, err := ParseUpstream(a.Upstream)
	if err != nil {
		return "", err
	}
	clientID := opts.ClientID
	if clientID == "" {
		clientID = DefaultClientID
	}
	count := opts.RateCount
	if count <= 0 {
		count = DefaultRateCount
	}
	window := opts.RateWindow
	if window <= 0 {
		window = DefaultRateWindow
	}
	prefix := RoutePrefix(a)
	var b strings.Builder
	b.WriteString("  - id: app-" + a.Name + "\n")
	b.WriteString("    uri: " + prefix + "/*\n")
	b.WriteString("    host: " + GatewayHost + "\n")
	b.WriteString("    upstream:\n")
	b.WriteString("      type: roundrobin\n")
	b.WriteString("      scheme: " + t.Scheme + "\n")
	b.WriteString("      nodes:\n")
	b.WriteString("        \"" + t.Host + ":" + strconv.Itoa(t.Port) + "\": 1\n")
	b.WriteString("    plugins:\n")
	if opts.Issuer != "" {
		b.WriteString("      openid-connect:\n")
		b.WriteString("        discovery: " + strings.TrimSuffix(opts.Issuer, "/") + "/.well-known/openid-configuration\n")
		b.WriteString("        client_id: " + clientID + "\n")
		b.WriteString("        client_secret: \"${{FOSYXID_CLIENT_SECRET}}\"\n")
		b.WriteString("        bearer_only: true\n")
	} else {
		b.WriteString("      jwt-auth: {}\n")
	}
	b.WriteString("      limit-count:\n")
	b.WriteString("        count: " + strconv.Itoa(count) + "\n")
	b.WriteString("        time_window: " + strconv.Itoa(window) + "\n")
	b.WriteString("        key: remote_addr\n")
	b.WriteString("        rejected_code: 429\n")
	b.WriteString("      proxy-rewrite:\n")
	b.WriteString("        regex_uri:\n")
	b.WriteString("          - \"^" + prefix + "/(.*)\"\n")
	b.WriteString("          - \"/$1\"\n")
	return b.String(), nil
}

// GenerateConfig maakt het volledige apisix.yaml (standalone): "routes:\n" gevolgd door RenderRoute per app (volgorde
// van apps; een fout van RenderRoute teruggeven met de appnaam erin), en als laatste regel "#END\n" (APISIX-eindmarkering).
// Zonder apps: "routes: []\n#END\n".
func GenerateConfig(apps []App, opts ConfigOptions) (string, error) {
	if len(apps) == 0 {
		return "routes: []\n#END\n", nil
	}
	var b strings.Builder
	b.WriteString("routes:\n")
	for _, a := range apps {
		r, err := RenderRoute(a, opts)
		if err != nil {
			return "", fmt.Errorf("app %s: %w", a.Name, err)
		}
		b.WriteString(r)
	}
	b.WriteString("#END\n")
	return b.String(), nil
}

// TokenizeYAML splitst YAML-tekst in regels. Sla lege regels en regels waarvan de getrimde tekst met '#' begint over
// (dus ook "#END"). Indent = aantal spaties vooraan; een tab in de inspringing geeft een fout
// ("line N: tabs are not allowed"). Text = regel zonder inspringing en zonder spaties/\r achteraan. No = regelnummer vanaf 1.
func TokenizeYAML(text string) ([]YAMLLine, error) {
	var out []YAMLLine
	for i, raw := range strings.Split(text, "\n") {
		no := i + 1
		line := strings.TrimRight(raw, " \r\t")
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := 0
		for indent < len(line) && line[indent] == ' ' {
			indent++
		}
		if indent < len(line) && line[indent] == '\t' {
			return nil, fmt.Errorf("line %d: tabs are not allowed", no)
		}
		body := line[indent:]
		if strings.HasPrefix(body, "#") {
			continue
		}
		out = append(out, YAMLLine{No: no, Indent: indent, Text: body})
	}
	return out, nil
}

// ParseScalar zet een waarde-tekst om: "{}" -> map[string]any{}; "[]" -> []any{}; tekst tussen dubbele of enkele
// aanhalingstekens -> de inhoud zonder aanhalingstekens (string); "true"/"false" -> bool; een geheel getal (optioneel
// met '-') -> int; "null" of "~" -> nil; al het andere -> de tekst zelf (string).
func ParseScalar(s string) any {
	s = strings.TrimSpace(s)
	switch s {
	case "{}":
		return map[string]any{}
	case "[]":
		return []any{}
	case "true":
		return true
	case "false":
		return false
	case "null", "~":
		return nil
	}
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return s
}

// SplitKeyValue splitst "sleutel: waarde" of "sleutel:" in (key, rest, true). De sleutel mag tussen aanhalingstekens
// staan en dan mag hij ':' bevatten ("\"id:8080\": 1" -> key id:8080, rest "1"). Zonder aanhalingstekens is de
// scheiding de eerste ": " of een ':' aan het einde van de tekst. Een tekst die helemaal één quoted waarde is
// ("\"^/id/v1/(.*)\"") of geen scheiding heeft ("- x", "plain") geeft ("", "", false). rest is getrimd.
func SplitKeyValue(text string) (key, rest string, ok bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", "", false
	}
	if text[0] == '"' || text[0] == '\'' {
		q := text[0]
		end := strings.IndexByte(text[1:], q)
		if end < 0 {
			return "", "", false
		}
		end++
		after := text[end+1:]
		if after == ":" {
			return text[1:end], "", true
		}
		if strings.HasPrefix(after, ": ") {
			return text[1:end], strings.TrimSpace(after[2:]), true
		}
		return "", "", false
	}
	if i := strings.Index(text, ": "); i >= 0 {
		if i == 0 {
			return "", "", false
		}
		return text[:i], strings.TrimSpace(text[i+2:]), true
	}
	if strings.HasSuffix(text, ":") && len(text) > 1 {
		return text[:len(text)-1], "", true
	}
	return "", "", false
}

// ParseYAMLBlock leest het blok dat op lines[pos] begint met precies deze inspringing en geeft de waarde en de index
// van de eerste regel die er niet meer bij hoort. Ondersteunde subset van YAML:
//   - Map: opeenvolgende regels met Indent == indent en "key: waarde" (SplitKeyValue). Waarde leeg en de volgende regel
//     is dieper ingesprongen: parse die als blok op diens Indent (ParseYAMLBlock recursief). Waarde leeg zonder
//     dieper blok: nil. Anders ParseScalar(rest). Resultaat map[string]any. Dubbele sleutel -> fout "line N: duplicate key X".
//   - Lijst: regels met Indent == indent waarvan Text met "- " begint (of precies "-" is). Resultaat []any. Rest na
//     "- ": leeg -> diepere blok erna; SplitKeyValue ok -> een map: maak een kopie van de regel met Indent: indent+2 en
//     Text: rest, en parse een map-blok op indent+2 (volgende sleutels van het item staan op indent+2); anders ParseScalar(rest).
//   - Een blok van één enkele regel zonder "key:" (bv. "{}" of "[]" onder "nodes:") is een scalar.
//   - Een regel met Indent kleiner dan indent beëindigt het blok; een regel met grotere Indent die nergens bij hoort,
//     of een regel zonder "key:" in een map, is een fout met regelnummer ("line N: unexpected ...").
func ParseYAMLBlock(lines []YAMLLine, pos, indent int) (any, int, error) {
	if pos >= len(lines) || lines[pos].Indent < indent {
		return nil, pos, nil
	}
	first := lines[pos]
	if first.Indent > indent {
		return nil, pos, fmt.Errorf("line %d: unexpected indentation", first.No)
	}
	isItem := func(t string) bool { return t == "-" || strings.HasPrefix(t, "- ") }

	// Hersteld: een alleenstaande scalar-regel (bv. "{}" onder "nodes:") is een geldige waarde.
	if !isItem(first.Text) {
		if _, _, ok := SplitKeyValue(first.Text); !ok {
			if pos+1 >= len(lines) || lines[pos+1].Indent < indent {
				if first.Text == "{}" || first.Text == "[]" {
					return ParseScalar(first.Text), pos + 1, nil
				}
			}
		}
	}

	if isItem(first.Text) {
		list := []any{}
		for pos < len(lines) {
			l := lines[pos]
			if l.Indent < indent {
				break
			}
			if l.Indent > indent {
				return nil, pos, fmt.Errorf("line %d: unexpected indentation", l.No)
			}
			if !isItem(l.Text) {
				break
			}
			rest := strings.TrimSpace(strings.TrimPrefix(l.Text, "-"))
			if rest == "" {
				if pos+1 < len(lines) && lines[pos+1].Indent > indent {
					v, next, err := ParseYAMLBlock(lines, pos+1, lines[pos+1].Indent)
					if err != nil {
						return nil, next, err
					}
					list = append(list, v)
					pos = next
				} else {
					list = append(list, nil)
					pos++
				}
				continue
			}
			if _, _, ok := SplitKeyValue(rest); ok {
				cp := make([]YAMLLine, len(lines))
				copy(cp, lines)
				cp[pos] = YAMLLine{No: l.No, Indent: indent + 2, Text: rest}
				v, next, err := ParseYAMLBlock(cp, pos, indent+2)
				if err != nil {
					return nil, next, err
				}
				list = append(list, v)
				pos = next
				continue
			}
			list = append(list, ParseScalar(rest))
			pos++
		}
		return list, pos, nil
	}

	m := map[string]any{}
	for pos < len(lines) {
		l := lines[pos]
		if l.Indent < indent {
			break
		}
		if l.Indent > indent {
			return nil, pos, fmt.Errorf("line %d: unexpected indentation", l.No)
		}
		key, rest, ok := SplitKeyValue(l.Text)
		if !ok {
			return nil, pos, fmt.Errorf("line %d: unexpected line %q", l.No, l.Text)
		}
		if _, dup := m[key]; dup {
			return nil, pos, fmt.Errorf("line %d: duplicate key %s", l.No, key)
		}
		if rest == "" {
			if pos+1 < len(lines) && lines[pos+1].Indent > indent {
				v, next, err := ParseYAMLBlock(lines, pos+1, lines[pos+1].Indent)
				if err != nil {
					return nil, next, err
				}
				m[key] = v
				pos = next
			} else {
				m[key] = nil
				pos++
			}
			continue
		}
		m[key] = ParseScalar(rest)
		pos++
	}
	return m, pos, nil
}

// ParseYAML leest een hele YAML-tekst (de subset van ParseYAMLBlock): TokenizeYAML, lege tekst geeft nil, anders
// ParseYAMLBlock op de Indent van de eerste regel; blijven er regels over, dan een fout.
func ParseYAML(text string) (any, error) {
	lines, err := TokenizeYAML(text)
	if err != nil {
		return nil, err
	}
	if len(lines) == 0 {
		return nil, nil
	}
	v, next, err := ParseYAMLBlock(lines, 0, lines[0].Indent)
	if err != nil {
		return nil, err
	}
	if next != len(lines) {
		return nil, fmt.Errorf("line %d: unexpected content", lines[next].No)
	}
	return v, nil
}

// ValidateConfig controleert een apisix.yaml: ParseYAML moet slagen; de top is een map met sleutel "routes" die een lijst
// is (leeg mag). Elke route gaat langs validateRoute; route-ids moeten uniek zijn (fout "duplicate route id X").
// Fouten noemen de route ("routes[1]: ...").
func ValidateConfig(doc string) error {
	v, err := ParseYAML(doc)
	if err != nil {
		return err
	}
	top, ok := v.(map[string]any)
	if !ok {
		return errors.New("config must be a map with key routes")
	}
	raw, found := top["routes"]
	if !found {
		return errors.New("missing routes")
	}
	var list []any
	switch r := raw.(type) {
	case []any:
		list = r
	case nil:
		return errors.New("routes must be a list")
	default:
		return errors.New("routes must be a list")
	}
	seen := map[string]bool{}
	for i, route := range list {
		if err := validateRoute(route, i, seen); err != nil {
			return err
		}
	}
	return nil
}

// routeString geeft een niet-lege string-waarde van m[key], anders false.
func routeString(m map[string]any, key string) (string, bool) {
	s, ok := m[key].(string)
	return s, ok && s != ""
}

// validateUpstream controleert het upstream-blok van een route (prefix = "routes[i]").
func validateUpstream(r map[string]any, p string) error {
	up, ok := r["upstream"].(map[string]any)
	if !ok {
		return errors.New(p + ": missing upstream")
	}
	for _, k := range []string{"type", "scheme"} {
		if _, ok := routeString(up, k); !ok {
			return errors.New(p + ": upstream missing " + k)
		}
	}
	nodes, ok := up["nodes"].(map[string]any)
	if !ok || len(nodes) == 0 {
		return errors.New(p + ": upstream nodes must be a non-empty map")
	}
	for k, v := range nodes {
		i := strings.LastIndex(k, ":")
		if i < 1 || i == len(k)-1 {
			return errors.New(p + ": node " + k + " must be host:port")
		}
		if n, ok := v.(int); !ok || n < 1 {
			return errors.New(p + ": node " + k + " weight must be an integer >= 1")
		}
	}
	return nil
}

// validatePlugins controleert het plugins-blok van een route (prefix = "routes[i]").
func validatePlugins(r map[string]any, p string) error {
	pl, ok := r["plugins"].(map[string]any)
	if !ok {
		return errors.New(p + ": missing plugins")
	}
	lc, ok := pl["limit-count"].(map[string]any)
	if !ok {
		return errors.New(p + ": missing limit-count")
	}
	for _, k := range []string{"count", "time_window"} {
		if n, ok := lc[k].(int); !ok || n <= 0 {
			return errors.New(p + ": limit-count " + k + " must be an integer > 0")
		}
	}
	pr, ok := pl["proxy-rewrite"].(map[string]any)
	if !ok {
		return errors.New(p + ": missing proxy-rewrite")
	}
	rx, ok := pr["regex_uri"].([]any)
	if !ok || len(rx) != 2 {
		return errors.New(p + ": proxy-rewrite regex_uri must be a list of 2 strings")
	}
	for _, x := range rx {
		if _, ok := x.(string); !ok {
			return errors.New(p + ": proxy-rewrite regex_uri must be a list of 2 strings")
		}
	}
	_, jwt := pl["jwt-auth"]
	_, oidc := pl["openid-connect"]
	if !jwt && !oidc {
		return errors.New(p + ": no authentication plugin")
	}
	return nil
}

// validateRoute controleert één route (idx telt vanaf 0, voor de foutmelding "routes[idx]: ..."): een map met niet-lege
// strings id (die nog niet in seen staat; voeg hem toe), uri (begint met "/" en eindigt op "/*") en host;
// upstream: map met type, scheme en een niet-lege map nodes waarvan elke sleutel "host:poort" is en elke waarde een
// int >= 1; plugins: map met limit-count (count en time_window ints > 0), proxy-rewrite (met regex_uri: lijst
// van precies 2 strings) en minstens één van "jwt-auth" of "openid-connect" (key moet bestaan). Eerste fout teruggeven,
// bv. errors.New("routes[0]: missing host"), "routes[0]: no authentication plugin".
func validateRoute(route any, idx int, seen map[string]bool) error {
	p := fmt.Sprintf("routes[%d]", idx)
	r, ok := route.(map[string]any)
	if !ok {
		return errors.New(p + ": must be a map")
	}
	id, ok := routeString(r, "id")
	if !ok {
		return errors.New(p + ": missing id")
	}
	if seen[id] {
		return fmt.Errorf("%s: duplicate route id %s", p, id)
	}
	seen[id] = true
	uri, ok := routeString(r, "uri")
	if !ok || !strings.HasPrefix(uri, "/") || !strings.HasSuffix(uri, "/*") {
		return errors.New(p + ": uri must start with / and end with /*")
	}
	if _, ok := routeString(r, "host"); !ok {
		return errors.New(p + ": missing host")
	}
	if err := validateUpstream(r, p); err != nil {
		return err
	}
	return validatePlugins(r, p)
}
