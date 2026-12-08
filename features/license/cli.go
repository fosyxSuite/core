package license

import (
	"fmt"
	"io"
	"os"
	"time"
)

// CLIEnv bundelt alles wat de commandline-tool van buiten nodig heeft, zodat tests het kunnen vervangen.
type CLIEnv struct {
	Stdout    io.Writer
	Stderr    io.Writer
	Now       func() time.Time
	Rand      io.Reader
	Getenv    func(string) string
	ReadFile  func(name string) ([]byte, error)
	WriteFile func(name string, data []byte, perm os.FileMode) error // mag een bestaand bestand NIET overschrijven
}

// RunCLI voert `fosyx-license <subcommando> [vlaggen]` uit en geeft de exit-code:
// 0 = gelukt, 1 = fout tijdens uitvoeren, 2 = verkeerd gebruik (geen/onbekend subcommando).
// Foutmeldingen gaan naar env.Stderr als "fout: <tekst>"; stdout blijft dan leeg (behalve bij verify).
func RunCLI(args []string, env CLIEnv) int {
	if len(args) == 0 {
		fmt.Fprintln(env.Stderr, "gebruik: fosyx-license keygen|issue|verify [vlaggen]")
		return 2
	}
	var err error
	switch args[0] {
	case "keygen":
		err = cmdKeygen(args[1:], env)
	case "issue":
		err = cmdIssue(args[1:], env)
	case "verify":
		err = cmdVerify(args[1:], env)
	default:
		fmt.Fprintf(env.Stderr, "fout: onbekend subcommando %q (gebruik keygen, issue of verify)\n", args[0])
		return 2
	}
	if err != nil {
		fmt.Fprintln(env.Stderr, "fout:", err)
		return 1
	}
	return 0
}
