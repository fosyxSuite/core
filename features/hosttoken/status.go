package hosttoken

import "fmt"

// UnexpectedStatusError is een onverwachte HTTP-status van Proxmox (bv. 404 van een reverse proxy die geen Proxmox is).
// errors.Is(e, ErrProxmoxFailed) is waar, dus het antwoord blijft HTTP 502 met code proxmox_fout.
type UnexpectedStatusError struct{ Status int }

func (e UnexpectedStatusError) Error() string {
	return fmt.Sprintf("proxmox_fout: Op dit adres antwoordt geen Proxmox (HTTP %d). Controleer het adres en de poort.", e.Status)
}

// Is maakt errors.Is(e, ErrProxmoxFailed) waar.
func (e UnexpectedStatusError) Is(target error) bool { return target == ErrProxmoxFailed }

// isDefaultPort is VERVALLEN (een expliciete poort blijft in het adres).
// TODO(bouwer): verwijder deze functie en het blok "if isDefaultPort(scheme, port) { return ... }" in NormalizeHostURL
// (logic.go): "https://x:443" -> "https://x:443", "http://x:80" -> "http://x:80"; zonder poort blijft ":8006"; werk de doc
// van NormalizeHostURL bij. Vervang daarna elke http.NewRequestWithContext naar c.spec.BaseURL in proxmox_client.go
// (do, Authenticate, de twee /version-aanroepen) door hosts.NewRequest(ctx, method, url, body), zodat de Host-header
// geen ":443" bevat (verbonden wordt nog steeds op de poort uit de URL). Importeer fosyx-platform/features/hosts.
func isDefaultPort(scheme, port string) bool { return false }

// mapStatus vertaalt de HTTP-status van een Proxmox-antwoord: 2xx => nil; 401 => ErrAdminLogin; elke andere status
// (404, 403, 5xx, ...) => UnexpectedStatusError{Status: code}.
func mapStatus(code int) error {
	switch {
	case code >= 200 && code <= 299:
		return nil
	case code == 401:
		return ErrAdminLogin
	}
	return UnexpectedStatusError{Status: code}
}
