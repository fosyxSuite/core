package auth

import (
	"net/url"
	"strconv"
)

// ValidateListQuery controleert de ruwe queryparameters limit en offset van GET /api/v1/users.
// Niet aanwezig of leeg is geldig (de standaardwaarden gelden dan). Aanwezig maar geen geheel getal ->
// fields["limit"] / fields["offset"] = "must be a whole number". limit moet 1..MaxListLimit zijn
// ("must be between 1 and 200", dus ook limit=0 en limit=-1 zijn fout); offset moet >= 0 zijn ("must be 0 or more").
// Geeft altijd een niet-nil map (leeg zonder fouten).
func ValidateListQuery(q url.Values) map[string]string {
	fields := map[string]string{}
	if s := q.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		switch {
		case err != nil:
			fields["limit"] = "must be a whole number"
		case n < 1 || n > MaxListLimit:
			fields["limit"] = "must be between 1 and 200"
		}
	}
	if s := q.Get("offset"); s != "" {
		n, err := strconv.Atoi(s)
		switch {
		case err != nil:
			fields["offset"] = "must be a whole number"
		case n < 0:
			fields["offset"] = "must be 0 or more"
		}
	}
	return fields
}
