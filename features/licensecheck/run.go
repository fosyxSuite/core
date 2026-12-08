package licensecheck

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Run is de commandline: args zonder programmanaam. Vlaggen (package flag): --gomod (standaard "go.mod"; leeg = overslaan),
// --sbom (CycloneDX-bestand, optioneel), --npm (package-lock.json, optioneel), --config (standaard
// "cmd/licensecheck/licenses.json"; ontbrekend bestand = lege Config), --modcache (standaard omgevingsvariabele GOMODCACHE,
// anders $GOPATH/pkg/mod, anders $HOME/go/pkg/mod), --strict.
// Stappen: lees bronnen (ParseGoMod, ParseSBOM, ParsePackageLock), ResolveGoLicenses met os.DirFS(modcache) (bestaat de cache
// niet: de go-deps blijven zonder licentie), MergeDeps, ParseConfig, Evaluate; schrijf FormatTable naar stdout en
// FormatProblems(results, strict) naar stderr; return ExitCode. Een leesbare-fout of ongeldig bestand: melding naar stderr
// met het bestandspad en return 2. Gebruik os.ReadFile; geen os.Exit.
func Run(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("licensecheck", flag.ContinueOnError)
	fl.SetOutput(stderr)
	gomodPath := fl.String("gomod", "go.mod", "pad naar go.mod (leeg = overslaan)")
	sbomPath := fl.String("sbom", "", "pad naar CycloneDX-SBOM (optioneel)")
	npmPath := fl.String("npm", "", "pad naar package-lock.json (optioneel)")
	configPath := fl.String("config", "cmd/licensecheck/licenses.json", "pad naar licenses.json")
	modCache := fl.String("modcache", runDefaultModCache(), "root van de Go-modulecache")
	strict := fl.Bool("strict", false, "onbekende licenties tellen als fout")
	if err := fl.Parse(args); err != nil {
		return 2
	}

	fail := func(path string, err error) int {
		fmt.Fprintf(stderr, "FOUT: %s: %v\n", path, err)
		return 2
	}

	var lists [][]Dependency

	if *gomodPath != "" {
		data, err := os.ReadFile(*gomodPath)
		if err != nil {
			return fail(*gomodPath, err)
		}
		gd, err := ParseGoMod(data)
		if err != nil {
			return fail(*gomodPath, err)
		}
		lists = append(lists, ResolveGoLicenses(gd, os.DirFS(*modCache)))
	}

	if *sbomPath != "" {
		data, err := os.ReadFile(*sbomPath)
		if err != nil {
			return fail(*sbomPath, err)
		}
		sd, err := ParseSBOM(data)
		if err != nil {
			return fail(*sbomPath, err)
		}
		lists = append(lists, sd)
	}

	if *npmPath != "" {
		data, err := os.ReadFile(*npmPath)
		if err != nil {
			return fail(*npmPath, err)
		}
		nd, err := ParsePackageLock(data)
		if err != nil {
			return fail(*npmPath, err)
		}
		lists = append(lists, nd)
	}

	cdata, err := os.ReadFile(*configPath)
	if err != nil && !os.IsNotExist(err) {
		return fail(*configPath, err)
	}
	cfg, err := ParseConfig(cdata)
	if err != nil {
		return fail(*configPath, err)
	}

	results := Evaluate(MergeDeps(lists...), cfg)
	fmt.Fprint(stdout, FormatTable(results))
	fmt.Fprint(stderr, FormatProblems(results, *strict))
	return ExitCode(results, *strict)
}

// runDefaultModCache geeft de standaardlocatie van de Go-modulecache.
func runDefaultModCache() string {
	if v := os.Getenv("GOMODCACHE"); v != "" {
		return v
	}
	if gp := os.Getenv("GOPATH"); gp != "" {
		return filepath.Join(gp, "pkg", "mod")
	}
	return filepath.Join(os.Getenv("HOME"), "go", "pkg", "mod")
}
