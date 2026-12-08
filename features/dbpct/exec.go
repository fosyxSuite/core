package dbpct

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"sync"

	"fosyx-platform/features/hosts"
)

// SystemRunner voert `pct` lokaal uit zonder shell. Het werkt alleen als Core op de Proxmox-node draait die de
// container host; de verbindingsgegevens worden genegeerd (de aanroeper heeft de host al gecontroleerd).
type SystemRunner struct {
	Bin string // standaard "pct"
}

type limitBuffer struct {
	buf bytes.Buffer
	max int
}

func (l *limitBuffer) Write(p []byte) (int, error) {
	if room := l.max - l.buf.Len(); room > 0 {
		if len(p) > room {
			l.buf.Write(p[:room])
		} else {
			l.buf.Write(p)
		}
	}
	return len(p), nil
}

// Run start pct met argv direct (exec.CommandContext, geen shell). Een niet-nul exitcode is geen fout.
func (r SystemRunner) Run(ctx context.Context, _ hosts.Conn, argv []string, maxOutput int) ([]byte, int, error) {
	if maxOutput <= 0 {
		maxOutput = DefaultMaxOutput
	}
	bin := r.Bin
	if bin == "" {
		bin = "pct"
	}
	lb := &limitBuffer{max: maxOutput + 1}
	cmd := exec.CommandContext(ctx, bin, argv...)
	cmd.Stdout, cmd.Stderr = lb, lb
	err := cmd.Run()
	if ee, ok := err.(*exec.ExitError); ok {
		return lb.buf.Bytes(), ee.ExitCode(), nil
	}
	return lb.buf.Bytes(), 0, err
}

// Call is een geregistreerde aanroep van FakeRunner.
type Call struct {
	Conn hosts.Conn
	Args []string
}

// FakeRunner is de gesimuleerde uitvoerder voor tests: registreert aanroepen en voert niets uit.
type FakeRunner struct {
	mu    sync.Mutex
	Calls []Call
	Out   string
	Exit  int
	Err   error
}

// Run registreert de aanroep en geeft de ingestelde uitvoer terug.
func (f *FakeRunner) Run(_ context.Context, c hosts.Conn, argv []string, _ int) ([]byte, int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls = append(f.Calls, Call{Conn: c, Args: append([]string(nil), argv...)})
	return []byte(f.Out), f.Exit, f.Err
}

// Executor voert Commands uit via een Runner.
type Executor struct {
	Runner    Runner
	MaxOutput int
	Log       func(line string)
}

// Do controleert c (BuildArgv), logt de gemaskeerde regel en voert pct uit. Bij een fout van de controle is de runner niet
// aangeroepen. Uitvoer, fouten en log zijn gemaskeerd voor c.Secrets en het token van conn.
func (e *Executor) Do(ctx context.Context, conn hosts.Conn, c Command) (Result, error) {
	argv, err := BuildArgv(c)
	if err != nil {
		return Result{}, err
	}
	secrets := append(append([]string(nil), c.Secrets...), conn.TokenSecret)
	if e.Log != nil {
		e.Log(LogLine(argv, secrets))
	}
	out, code, rerr := e.Runner.Run(ctx, conn, argv, e.MaxOutput)
	text, cut := TruncateOutput(string(out), e.MaxOutput)
	res := Result{Output: MaskSecrets(text, secrets...), Truncated: cut, ExitCode: code}
	if rerr != nil {
		return res, fmt.Errorf("pct %s: %s", argv[0], MaskSecrets(rerr.Error(), secrets...))
	}
	return res, nil
}
