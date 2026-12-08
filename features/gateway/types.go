package gateway

// Redis-sleutel en standaardwaarden.
const (
	AppsKey           = "gateway:apps"
	GatewayHost       = "api.fosyx.com"
	DefaultVersion    = "v1"
	DefaultRateCount  = 100
	DefaultRateWindow = 60 // seconden
	DefaultClientID   = "fosyx-api"
)

// App is een geregistreerde app. Het pad op de gateway is /<name>/<version>.
type App struct {
	Name     string `json:"name"`
	Upstream string `json:"upstream"`
	Version  string `json:"version"`
}

// AppInput is de body van POST /api/v1/gateway/apps. Lege version betekent "v1".
type AppInput struct {
	Name     string `json:"name"`
	Upstream string `json:"upstream"`
	Version  string `json:"version"`
}

// ConfigOptions stuurt de gegenereerde APISIX-configuratie. Nulwaarden krijgen de standaard.
// Issuer gevuld = plugin openid-connect (discovery op Issuer), leeg = jwt-auth.
type ConfigOptions struct {
	Issuer     string
	ClientID   string // standaard DefaultClientID
	RateCount  int    // standaard DefaultRateCount
	RateWindow int    // seconden, standaard DefaultRateWindow
}

// UpstreamTarget is een upstream-URL uit elkaar gehaald.
type UpstreamTarget struct {
	Scheme string // "http" of "https"
	Host   string
	Port   int
}

// YAMLLine is één betekenisvolle regel van een YAML-tekst (geen leeg, geen commentaar).
type YAMLLine struct {
	No     int    // regelnummer in de tekst, vanaf 1
	Indent int    // aantal spaties vooraan
	Text   string // zonder inspringing en zonder spaties achteraan
}
