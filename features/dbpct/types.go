package dbpct

import (
	"context"
	"time"

	"fosyx-platform/features/hosts"
)

// Toegestane subcommando's van pct.
const (
	SubExec = "exec"
	SubPush = "push"
)

// DefaultMaxOutput is de standaardlimiet voor uitvoer in bytes.
const DefaultMaxOutput = 64 * 1024

// Mask vervangt een geheim in uitvoer en log.
const Mask = "***"

// ExecTimeout is de maximale looptijd van één commando in een container.
const ExecTimeout = 2 * time.Minute

// AllowedSubcommands is de vaste allowlist van pct-subcommando's.
var AllowedSubcommands = map[string]bool{SubExec: true, SubPush: true}

// AllowedPrograms zijn de programma's die in een container gestart mogen worden (kale naam).
// "post_install.sh" is een symlink naar het script van het YugabyteDB-tarball (altijd zonder argumenten);
// "sh" en "bash" blijven bewust verboden.
var AllowedPrograms = map[string]bool{
	"apt-get": true, "cat": true, "chmod": true, "chown": true, "chronyc": true,
	"ln": true, "mkdir": true, "sysctl": true, "systemctl": true, "tar": true,
	"test": true, "useradd": true, "yugabyted": true, "post_install.sh": true,
}

// AllowedOptions zijn per programma de opties (argumenten die met "-" beginnen) die zijn toegestaan. De optienaam is het
// deel vóór de eerste "=" ("--join=10.0.0.1" is "--join"). Een programma dat hier niet of met een lege lijst staat, accepteert
// geen enkele optie. Gevaarlijke opties (tar --to-command, tar --checkpoint-action, apt-get -o) staan er bewust niet in.
// Argumenten zonder streepje (paden, subcommando's als "install") zijn vrij.
var AllowedOptions = map[string][]string{
	"apt-get":         {"-y", "-q", "--no-install-recommends"},
	"cat":             {},
	"chmod":           {"-R"},
	"chown":           {"-R"},
	"chronyc":         {},
	"ln":              {"-s", "-f", "-sf", "-fs"},
	"mkdir":           {"-p"},
	"sysctl":          {"--system", "-p", "-n"},
	"systemctl":       {"--now", "--no-pager"},
	"tar":             {"-x", "-z", "-f", "-xzf", "-C", "--strip-components"},
	"test":            {"-e", "-f", "-d", "-x"},
	"useradd":         {"-m", "-r", "-s", "-d", "-g", "-G", "-M", "-U", "--system", "--create-home", "--shell", "--home-dir", "--gid", "--user-group", "--password"},
	"yugabyted":       {"--advertise_address", "--base_dir", "--master_flags", "--tserver_flags", "--join", "--cloud_location", "--fault_tolerance"},
	"post_install.sh": {},
}

// Command is één aanvraag. Voor exec: VMID, Program, Args. Voor push: VMID, Src (host), Dst (container), Perms (optioneel, octaal).
type Command struct {
	Sub     string
	VMID    int
	Program string
	Args    []string
	Src     string
	Dst     string
	Perms   string
	Secrets []string // waarden die in uitvoer, fouten en log gemaskeerd worden
}

// Result is het resultaat van een uitvoering.
type Result struct {
	Output    string // begrensd en gemaskeerd
	Truncated bool
	ExitCode  int
}

// Runner start pct zonder shell en geeft samengevoegde stdout+stderr terug. c zijn de verbindingsgegevens van de host
// (met het ontsleutelde token): een lokale runner mag ze negeren, een SSH- of agent-runner heeft ze nodig.
// Een exitcode ongelijk aan 0 is GEEN fout; err is alleen gezet als het proces niet gestart of niet afgerond kon worden.
type Runner interface {
	Run(ctx context.Context, c hosts.Conn, argv []string, maxOutput int) (out []byte, exitCode int, err error)
}

// ExecInput is de body van POST /api/v1/hosts/{id}/containers/{vmid}/exec.
type ExecInput struct {
	Program string   `json:"program"`
	Args    []string `json:"args"`
}

// ExecResult is het antwoord: exitcode en (begrensde, gemaskeerde) uitvoer.
type ExecResult struct {
	ExitCode  int    `json:"exit_code"`
	Output    string `json:"output"`
	Truncated bool   `json:"truncated"`
}
