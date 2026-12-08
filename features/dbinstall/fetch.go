package dbinstall

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
)

// Fetch levert het YugabyteDB-tarball van version in dir, gecontroleerd en met hergebruik. Geeft (pad, "<sha256>  <bestandsnaam>").
// Stappen:
//  1. rel, ok := f.Releases[version]; niet gevonden: return fmt.Errorf("%w: %s", ErrValidation, VersionProblem(version, <gesorteerde sleutels van f.Releases>)),
//     vóór enig HTTP-verzoek.
//  2. name, err := tarballFileName(version); os.MkdirAll(dir, 0o755); path = filepath.Join(dir, name); client = f.Client of http.DefaultClient.
//  3. text, err := getText(ctx, client, rel.SHA256URL, 4096) (het checksumbestand). Is ParseChecksum(text) ongeldig: verwijder een
//     eventueel bestaand path en geef die fout ("checksum klopt niet") terug, zonder de tarball te downloaden.
//  4. HERGEBRUIK: bestaat path al en geeft VerifyTarball(path, text) nil, dan NIET opnieuw downloaden: return path, sum+"  "+name, nil.
//     Bestaat het wel maar klopt het niet (beschadigd/oude versie): os.Remove(path) en ga door.
//  5. downloadFile(ctx, client, rel.URL, path); fout: geef hem terug.
//  6. sum, err := VerifyTarball(path, text); bij een fout: os.Remove(path) en geef de fout terug (bevat "checksum klopt niet").
//  7. return path, sum+"  "+name, nil. Zo vergelijkt steps.go (SHA-256) altijd met wat hier al gecontroleerd is.
//
// Foutmeldingen noemen URL's alleen via safeURL (real.go). Verandert steps.go niet.
func (f *HTTPFetcher) Fetch(ctx context.Context, version, dir string) (string, string, error) {
	rel, ok := f.Releases[version]
	if !ok {
		keys := make([]string, 0, len(f.Releases))
		for k := range f.Releases {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		return "", "", fmt.Errorf("%w: %s", ErrValidation, VersionProblem(version, keys))
	}

	name, err := tarballFileName(version)
	if err != nil {
		return "", "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}
	path := filepath.Join(dir, name)

	client := f.Client
	if client == nil {
		client = http.DefaultClient
	}

	text, err := getText(ctx, client, rel.SHA256URL, 4096)
	if err != nil {
		return "", "", err
	}
	if _, _, err := ParseChecksum(text); err != nil {
		os.Remove(path)
		return "", "", err
	}

	if _, statErr := os.Stat(path); statErr == nil {
		if sum, err := VerifyTarball(path, text); err == nil {
			return path, sum + "  " + name, nil
		}
		os.Remove(path)
	}

	if err := downloadFile(ctx, client, rel.URL, path); err != nil {
		return "", "", err
	}

	sum, err := VerifyTarball(path, text)
	if err != nil {
		os.Remove(path)
		return "", "", err
	}
	return path, sum + "  " + name, nil
}

// getText doet een GET en geeft de body als tekst, maximaal max bytes (io.LimitReader). Status != 200: fout
// "get <safeURL>: unexpected status N". Transport- of leesfout: fout met safeURL (geen query of gebruikersnaam).
func getText(ctx context.Context, client *http.Client, u string, max int64) (string, error) {
	fail := func(err error) error {
		// Haal de *url.Error-wrapper weg, die de volledige URL (incl. query) bevat.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return fmt.Errorf("get %s: %w", safeURL(u), err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", fail(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fail(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get %s: unexpected status %d", safeURL(u), resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, max))
	if err != nil {
		return "", fail(err)
	}
	return string(b), nil
}

// downloadFile downloadt u naar path: schrijf eerst naar path+".part" (os.Create, io.Copy) en hernoem na succes naar path
// (os.Rename). Status != 200 of een kopieer-/schrijffout: verwijder het .part-bestand en geef een fout met safeURL(u).
func downloadFile(ctx context.Context, client *http.Client, u, path string) error {
	part := path + ".part"
	fail := func(err error) error {
		os.Remove(part)
		return fmt.Errorf("download %s: %w", safeURL(u), err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return fmt.Errorf("download %s: ongeldig verzoek", safeURL(u))
	}
	resp, err := client.Do(req)
	if err != nil {
		os.Remove(part)
		return fmt.Errorf("download %s: verzoek mislukt", safeURL(u))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		os.Remove(part)
		return fmt.Errorf("download %s: status %d", safeURL(u), resp.StatusCode)
	}

	f, err := os.Create(part)
	if err != nil {
		return fail(err)
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		return fail(err)
	}
	if err := f.Close(); err != nil {
		return fail(err)
	}
	if err := os.Rename(part, path); err != nil {
		return fail(err)
	}
	return nil
}
