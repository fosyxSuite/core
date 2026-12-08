package main

import (
	"fmt"
	"os"
	"path/filepath"

	"fosyx-platform/features/huisstijl"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "gebruik: fosyx-tokens <tokens.json> <fosyx-tokens.css>")
		os.Exit(2)
	}
	if err := generateFile(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintf(os.Stderr, "fosyx-tokens: %v\n", err)
		os.Exit(1)
	}
}

func generateFile(input, output string) error {
	data, err := os.ReadFile(input)
	if err != nil {
		return err
	}
	css, err := huisstijl.Generate(data)
	if err != nil {
		return fmt.Errorf("%s: %w", input, err)
	}
	return replaceCSS(output, css)
}

// replaceCSS vervangt het stylesheet atomair nadat het tijdelijke bestand is geschreven en gesloten.
func replaceCSS(path string, css []byte) (err error) {
	// Na succesvolle generatie wordt de CSS atomair opgeslagen en bij een fout wordt het tijdelijke bestand opgeruimd.
	temp, err := os.CreateTemp(filepath.Dir(path), ".fosyx-tokens-*.css")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = temp.Close()
			_ = os.Remove(temp.Name())
		}
	}()

	if _, err := temp.Write(css); err != nil {
		return err
	}
	if err := temp.Chmod(0644); err != nil {
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}
