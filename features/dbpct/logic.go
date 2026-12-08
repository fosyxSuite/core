package dbpct

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var permsRe = regexp.MustCompile(`^[0-7]{3,4}$`)

// ParseVMID zet de tekst uit het pad om naar een containernummer. De tekst wordt getrimd en mag alleen uit cijfers
// bestaan (geen teken, punt, spatie of letter, dus "abc", "-5", "1.5", "+101", "1e3" en "" zijn fout). Daarna
// strconv.Atoi (te groot voor int is fout) en ValidVMID. Elke afwijking geeft 0 en ErrInvalidVMID.
func ParseVMID(s string) (int, error) {
	t := strings.TrimSpace(s)
	if t == "" {
		return 0, ErrInvalidVMID
	}
	for i := 0; i < len(t); i++ {
		if t[i] < '0' || t[i] > '9' {
			return 0, ErrInvalidVMID
		}
	}
	n, err := strconv.Atoi(t)
	if err != nil {
		return 0, ErrInvalidVMID
	}
	if err := ValidVMID(n); err != nil {
		return 0, ErrInvalidVMID
	}
	return n, nil
}

// ValidVMID controleert een containernummer.
// Geldig: 100 <= id <= 999999999. Anders ErrInvalidVMID.
func ValidVMID(id int) error {
	if id >= 100 && id <= 999999999 {
		return nil
	}
	return ErrInvalidVMID
}

// ValidPath controleert een pad (host of container).
// Fout ErrInvalidPath als: leeg, langer dan 255 tekens, niet beginnend met "/", een segment ".." bevat,
// of een teken buiten A-Za-z0-9 . _ / + - bevat (dus geen spaties, ;, $, `, newline, NUL, *).
func ValidPath(p string) error {
	if p == "" || len(p) > 255 || p[0] != '/' {
		return ErrInvalidPath
	}
	for _, r := range p {
		ok := (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') ||
			r == '.' || r == '_' || r == '/' || r == '+' || r == '-'
		if !ok {
			return ErrInvalidPath
		}
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return ErrInvalidPath
		}
	}
	return nil
}

// CheckSubcommand geeft nil als sub in AllowedSubcommands staat, anders ErrNotAllowed.
// Hoofdlettergevoelig: "EXEC" en "exec " zijn niet toegestaan.
func CheckSubcommand(sub string) error {
	if AllowedSubcommands[sub] {
		return nil
	}
	return ErrNotAllowed
}

// CheckProgram geeft nil als prog (kale naam, exact) in AllowedPrograms staat, anders ErrNotAllowed.
// Een naam met "/" of spatie is dus altijd ErrNotAllowed.
func CheckProgram(prog string) error {
	if strings.ContainsAny(prog, "/ ") {
		return ErrNotAllowed
	}
	if AllowedPrograms[prog] {
		return nil
	}
	return ErrNotAllowed
}

// CheckOptions controleert de opties van een toegestaan programma prog tegen AllowedOptions[prog]. Een argument is een
// optie als het met "-" begint (ook "-" en "--" zelf). De optienaam is het deel vóór de eerste "=" (of het hele
// argument). Staat de optienaam niet EXACT in AllowedOptions[prog] (hoofdlettergevoelig; een onbekend programma heeft geen
// opties), dan ErrNotAllowed. Argumenten die niet met "-" beginnen worden hier niet gecontroleerd. Geen opties: nil.
func CheckOptions(prog string, args []string) error {
	allowed := AllowedOptions[prog]
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			continue
		}
		name := a
		if i := strings.IndexByte(a, '='); i >= 0 {
			name = a[:i]
		}
		ok := false
		for _, o := range allowed {
			if o == name {
				ok = true
				break
			}
		}
		if !ok {
			return ErrNotAllowed
		}
	}
	return nil
}

// CheckArgs controleert exec-argumenten. Volgorde: (1) meer dan 64 argumenten, een argument langer dan 4096 bytes of een
// argument met een NUL-byte: ErrInvalidArg. (2) een argument met een shell-meta-teken: ErrShellMeta. Meta-tekens zijn
// ; | & > < ` (backtick), de reeks "$(" en een regeleinde (\n of \r). Andere tekens (spaties, aanhalingstekens, een
// losse $, *, ~, ü) zijn gewone tekst: de argumenten gaan als losse lijst naar pct, nooit via een shell. nil of leeg: nil.
func CheckArgs(args []string) error {
	if len(args) > 64 {
		return ErrInvalidArg
	}
	for _, a := range args {
		if len(a) > 4096 || strings.ContainsRune(a, 0) {
			return ErrInvalidArg
		}
	}
	for _, a := range args {
		if strings.ContainsAny(a, ";|&><`\n\r") || strings.Contains(a, "$(") {
			return ErrShellMeta
		}
	}
	return nil
}

// BuildArgv maakt de argumentlijst voor het pct-programma (zonder "pct" zelf) uit c.
// Volgorde van controles: CheckSubcommand, ValidVMID, daarna per subcommando.
//
//	exec: CheckProgram(c.Program), CheckArgs(c.Args), CheckOptions(c.Program, c.Args); resultaat ["exec", "<vmid>", "--", Program, Args...]
//	push: ValidPath(c.Src), ValidPath(c.Dst); Perms leeg of ^[0-7]{3,4}$ (anders ErrInvalidArg);
//	      resultaat ["push", "<vmid>", Src, Dst] en bij Perms ook "--perms", Perms erachter.
//
// Argumenten blijven losse elementen; er wordt niets samengevoegd of geciteerd.
func BuildArgv(c Command) ([]string, error) {
	if err := CheckSubcommand(c.Sub); err != nil {
		return nil, err
	}
	if err := ValidVMID(c.VMID); err != nil {
		return nil, err
	}
	vmid := strconv.Itoa(c.VMID)
	if c.Sub == SubExec {
		return buildExec(c, vmid)
	}
	return buildPush(c, vmid)
}

func buildExec(c Command, vmid string) ([]string, error) {
	if err := CheckProgram(c.Program); err != nil {
		return nil, err
	}
	if err := CheckArgs(c.Args); err != nil {
		return nil, err
	}
	if err := CheckOptions(c.Program, c.Args); err != nil {
		return nil, err
	}
	argv := []string{SubExec, vmid, "--", c.Program}
	return append(argv, c.Args...), nil
}

func buildPush(c Command, vmid string) ([]string, error) {
	if err := ValidPath(c.Src); err != nil {
		return nil, err
	}
	if err := ValidPath(c.Dst); err != nil {
		return nil, err
	}
	argv := []string{SubPush, vmid, c.Src, c.Dst}
	if c.Perms != "" {
		if !permsRe.MatchString(c.Perms) {
			return nil, ErrInvalidArg
		}
		argv = append(argv, "--perms", c.Perms)
	}
	return argv, nil
}

// TruncateOutput kapt s af op max bytes (op een geldige UTF-8-grens, nooit midden in een teken).
// Geeft (s, false) als s niet langer is dan max; anders (afgekapte tekst + "\n[uitvoer afgekapt]", true).
// max <= 0 betekent DefaultMaxOutput.
func TruncateOutput(s string, max int) (string, bool) {
	if max <= 0 {
		max = DefaultMaxOutput
	}
	if len(s) <= max {
		return s, false
	}
	cut := 0
	for i := range s {
		if i > max {
			break
		}
		cut = i
	}
	return s[:cut] + "\n[uitvoer afgekapt]", true
}

// MaskSecrets vervangt elk niet-leeg geheim in s door Mask. Langere geheimen eerst
// (zodat een geheim dat deel is van een ander geheim niets overlaat).
func MaskSecrets(s string, secrets ...string) string {
	var nonEmpty []string
	for _, secret := range secrets {
		if secret != "" {
			nonEmpty = append(nonEmpty, secret)
		}
	}
	sort.Slice(nonEmpty, func(i, j int) bool { return len(nonEmpty[i]) > len(nonEmpty[j]) })
	for _, secret := range nonEmpty {
		s = strings.ReplaceAll(s, secret, Mask)
	}
	return s
}

// secretFlags zijn opties waarvan het volgende element een geheim is.
var secretFlags = map[string]bool{"--password": true, "--passwd": true, "--token": true, "--secret": true}

// sensitiveName meldt of een sleutelnaam (hoofdletterongevoelig) pass, secret of token bevat.
func sensitiveName(k string) bool {
	k = strings.ToLower(k)
	return strings.Contains(k, "pass") || strings.Contains(k, "secret") || strings.Contains(k, "token")
}

// MaskArgs geeft een kopie van argv geschikt voor een log:
//   - het element na "--password", "--passwd", "--token" of "--secret" wordt Mask;
//   - "sleutel=waarde" (ook "--sleutel=waarde") waarvan de sleutel (hoofdletterongevoelig) "pass", "secret" of "token" bevat
//     wordt "sleutel=***" (voorvoegsel "--" blijft behouden);
//   - overige elementen: MaskSecrets(el, secrets...).
//
// Het origineel blijft ongewijzigd.
func MaskArgs(argv []string, secrets []string) []string {
	out := make([]string, len(argv))
	maskNext := false
	for i, a := range argv {
		if maskNext {
			out[i] = Mask
			maskNext = false
			continue
		}
		if secretFlags[a] {
			out[i] = a
			maskNext = true
			continue
		}
		if eq := strings.IndexByte(a, '='); eq > 0 && sensitiveName(a[:eq]) {
			out[i] = a[:eq+1] + Mask
			continue
		}
		out[i] = MaskSecrets(a, secrets...)
	}
	return out
}

// LogLine maakt één logregel: "pct " + MaskArgs(argv, secrets) gescheiden door spaties.
func LogLine(argv []string, secrets []string) string {
	return strings.Join(append([]string{"pct"}, MaskArgs(argv, secrets)...), " ")
}
