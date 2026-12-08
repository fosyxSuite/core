package hosts

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

// ErrTokenForbidden: geldig token op een bereikbare host, maar Proxmox weigert (403) door ontbrekende rechten, of GET /nodes
// geeft een lege lijst. errors.Is(ErrTokenForbidden, ErrTokenInvalid) is waar, zodat bestaande aanroepers ongewijzigd blijven werken.
var ErrTokenForbidden = fmt.Errorf("%w (403)", ErrTokenInvalid)

// StatusError vertaalt een HTTP-status van Proxmox naar een fout: 2xx geeft nil, 401 ErrTokenInvalid, 403 ErrTokenForbidden,
// elke andere status een ConnError met Kind ErrProxmoxStatus en de tekst "proxmox_status: Op dit adres antwoordt geen
// Proxmox (HTTP N). Controleer het adres en de poort." (N = de werkelijke status).
func StatusError(status int) error {
	switch {
	case status == http.StatusForbidden:
		return ErrTokenForbidden
	case status == http.StatusUnauthorized:
		return ErrTokenInvalid
	case status >= 200 && status < 300:
		return nil
	}
	return ConnError{Kind: ErrProxmoxStatus, Text: fmt.Sprintf("proxmox_status: Op dit adres antwoordt geen Proxmox (HTTP %d). Controleer het adres en de poort.", status)}
}

// probeDetail test de verbinding. forbidden is true bij een 403 of lege nodelijst op een bereikbare host: dan is er geen fout
// en een lege snapshot. Andere fouten gaan door MapProbeError (ErrTokenInvalid, ConnError of ErrHostUnreachable).
func probeDetail(ctx context.Context, a Adapter, c Conn) (Snapshot, bool, error) {
	err := a.Check(ctx, c)
	var snap Snapshot
	if err == nil {
		snap, err = a.Capacity(ctx, c)
	}
	switch {
	case err == nil:
		return snap, false, nil
	case errors.Is(err, ErrTokenForbidden):
		return Snapshot{Storage: []StorageInfo{}, Network: []NetIface{}}, true, nil
	}
	return Snapshot{}, false, MapProbeError(err)
}

// probeHost is probeDetail zonder het forbidden-bericht (de host wordt dan met lege capaciteit opgeslagen).
func probeHost(ctx context.Context, a Adapter, c Conn) (Snapshot, error) {
	snap, _, err := probeDetail(ctx, a, c)
	return snap, err
}
