package dbpct

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"strconv"
	"strings"
	"time"
)

// RemoteOp is een pct-opdracht vertaald naar SSH in de container: VMID, het shellcommando en (bij push) het lokale bronbestand.
type RemoteOp struct {
	VMID    int
	Command string
	Src     string // lokaal bestand dat als stdin naar Command gaat; leeg bij exec
}

// ShellQuote citeert één argument voor de shell in de container. Alleen tekens A-Za-z0-9 en _@%+=:,./- zonder meer; anders
// tussen enkele aanhalingstekens met ' als '\”. Leeg geeft ”.
func ShellQuote(s string) string {
	if s == "" {
		return "''"
	}
	safe := true
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || strings.IndexByte("_@%+=:,./-", c) >= 0) {
			safe = false
			break
		}
	}
	if safe {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// ParseRemote vertaalt de argv van BuildArgv (zonder "pct"):
//
//	["exec", vmid, "--", prog, args...]  -> Command = ShellQuote van prog en args, gescheiden door spaties; Src leeg
//	["push", vmid, src, dst]             -> Command "cat > <ShellQuote(dst)>", Src = src
//	["push", vmid, src, dst, "--perms", p] -> Command "cat > <dst> && chmod <p> <dst>" (dst gequote)
//
// VMID uit argv[1] (strconv.Atoi). Onbekend subcommando, te weinig elementen of ongeldig vmid: fout (ErrNotAllowed resp. ErrInvalidVMID).
func ParseRemote(argv []string) (RemoteOp, error) {
	if len(argv) < 2 {
		return RemoteOp{}, ErrNotAllowed
	}
	sub := argv[0]
	switch sub {
	case "exec":
		if len(argv) < 4 || argv[2] != "--" {
			return RemoteOp{}, ErrNotAllowed
		}
	case "push":
		if len(argv) != 4 && !(len(argv) == 6 && argv[4] == "--perms") {
			return RemoteOp{}, ErrNotAllowed
		}
	default:
		return RemoteOp{}, ErrNotAllowed
	}

	vmid, err := strconv.Atoi(argv[1])
	if err != nil {
		return RemoteOp{}, ErrInvalidVMID
	}
	if err := ValidVMID(vmid); err != nil {
		return RemoteOp{}, err
	}

	if sub == "exec" {
		parts := make([]string, 0, len(argv)-3)
		for _, a := range argv[3:] {
			parts = append(parts, ShellQuote(a))
		}
		return RemoteOp{VMID: vmid, Command: strings.Join(parts, " ")}, nil
	}

	dst := ShellQuote(argv[3])
	if len(argv) == 6 {
		return RemoteOp{
			VMID:    vmid,
			Command: "cat > " + dst + " && chmod " + ShellQuote(argv[5]) + " " + dst,
			Src:     argv[2],
		}, nil
	}
	return RemoteOp{VMID: vmid, Command: "cat > " + dst, Src: argv[2]}, nil
}

// PickIPv4 haalt uit de data van GET /nodes/{node}/lxc/{vmid}/interfaces (JSON-lijst met per interface "name", "inet",
// "inet6", "hwaddr") het eerste IPv4-adres (zonder /prefix) van een interface die niet "lo" heet en niet met "127." begint.
// Ongeldige JSON, lege lijst of geen adres: "".
func PickIPv4(raw []byte) string {
	var ifaces []struct {
		Name string `json:"name"`
		Inet string `json:"inet"`
	}
	if err := json.Unmarshal(raw, &ifaces); err != nil {
		return ""
	}
	for _, i := range ifaces {
		if i.Name == "lo" || i.Inet == "" {
			continue
		}
		ip, _, _ := strings.Cut(i.Inet, "/")
		if strings.HasPrefix(ip, "127.") {
			continue
		}
		parsed := net.ParseIP(ip)
		if parsed == nil || parsed.To4() == nil || strings.Contains(ip, ":") {
			continue
		}
		return ip
	}
	return ""
}

// WaitForIP roept poll aan tot die een niet-leeg IP geeft. Tussen pogingen sleep(IPPollInterval); na IPWaitMax in totaal
// (60 keer slapen, dus 61 pogingen) volgt de fout errors.New("geen IP-adres na 120 s"). Een fout van poll wordt als "geen IP
// gevonden" behandeld en pas bij time-out gemeld. ctx.Done() geeft ctx.Err().
func WaitForIP(ctx context.Context, poll func(context.Context) (string, error), sleep func(time.Duration)) (string, error) {
	maxSleeps := int(IPWaitMax / IPPollInterval)
	for i := 0; ; i++ {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}
		ip, err := poll(ctx)
		if err == nil && ip != "" {
			return ip, nil
		}
		if i >= maxSleeps {
			return "", errors.New("geen IP-adres na 120 s")
		}
		sleep(IPPollInterval)
	}
}

// UsePct is true als lookPath("pct") slaagt: Core draait op de Proxmox-node en SystemRunner blijft in gebruik.
func UsePct(lookPath func(string) (string, error)) bool {
	_, err := lookPath("pct")
	return err == nil
}
