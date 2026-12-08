package storage

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrQuotumVol: de upload zou het totaal van alle versies van de tenant boven het quotum brengen.
var ErrQuotumVol = errors.New("storage: quotum vol")

// DefaultQuota is het standaardquotum per tenant: 1 GiB.
const DefaultQuota int64 = 1 << 30

// QuotaEnv is de omgevingsvariabele voor het standaardquotum (bytes).
const QuotaEnv = "STORAGE_QUOTA_BYTES"

// Usage is het gebruik van één tenant: som van de grootte van alle versies, en het geldende quotum.
type Usage struct {
	Used  int64 `json:"gebruikt"`
	Quota int64 `json:"quotum"`
}

// ExceedsQuota is true als used+add boven quota uitkomt (precies gelijk mag).
func ExceedsQuota(used, add, quota int64) bool {
	return used+add > quota
}

// ParseQuota zet een configuratiewaarde om naar bytes. Leeg (na trimmen van spaties): DefaultQuota.
// Anders een geheel getal > 0 in bytes. Ongeldig, 0 of negatief: fout met uitleg (geen paniek).
// Voorbeelden: "" -> 1073741824; "2048" -> 2048; "abc" -> fout; "0" -> fout; "-5" -> fout.
func ParseQuota(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return DefaultQuota, nil
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("storage: ongeldig quotum %q: %w", raw, err)
	}
	if v <= 0 {
		return 0, fmt.Errorf("storage: ongeldig quotum %q: moet groter dan 0 zijn", raw)
	}
	return v, nil
}
