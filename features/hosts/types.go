package hosts

import (
	"strconv"
	"strings"
	"time"
)

// Statussen van een host.
const (
	StatusOnline  = "online"
	StatusOffline = "offline"
)

// CheckTimeout is de maximale wachttijd op de Proxmox-host.
const CheckTimeout = 10 * time.Second

// TemplateTimeout is de maximale totale wachttijd op Proxmox bij een templatevraag (meerdere aanroepen achter elkaar).
const TemplateTimeout = 30 * time.Second

// Uitkomsten van een templatedownload (veld status van TemplateDownloadResult).
const (
	TemplateStarted        = "started"
	TemplateAlreadyPresent = "already_present"
)

// TemplatePrivilege is het Proxmox-recht dat het API-token nodig heeft om templates te downloaden.
const TemplatePrivilege = "Datastore.AllocateTemplate"

// KeyEnv is de omgevingsvariabele met de AES-256-sleutel (base64 van 32 bytes, of 64 hex-tekens).
const KeyEnv = "HOSTS_TOKEN_KEY"

// MaxLabelLen is de maximale lengte van het label van een host (tekens).
const MaxLabelLen = 50

// HostInput is de body van POST /api/v1/hosts en POST /api/v1/hosts/check. Node, Label en
// ZelfondertekendAccepteren (standaard false: certificaat wordt gecontroleerd) zijn optioneel.
type HostInput struct {
	Naam                      string `json:"naam"`
	Adres                     string `json:"adres"`
	TokenID                   string `json:"token_id"`
	TokenSecret               string `json:"token_secret"`
	Node                      string `json:"node,omitempty"`
	Label                     string `json:"label,omitempty"`
	ZelfondertekendAccepteren bool   `json:"zelfondertekend_accepteren,omitempty"`
}

// Resource is totaal, gebruikt en vrij van één grootheid: CPU in kernen, geheugen en schijf in bytes.
type Resource struct {
	Totaal   float64 `json:"totaal"`
	Gebruikt float64 `json:"gebruikt"`
	Vrij     float64 `json:"vrij"`
}

// Capaciteit is de capaciteit van een host (of de som over hosts): CPU, geheugen en schijf.
type Capaciteit struct {
	CPU      Resource `json:"cpu"`
	Geheugen Resource `json:"geheugen"`
	Schijf   Resource `json:"schijf"`
}

// HostView is een host zonder token. LaatstGezien is het laatste moment dat de host antwoordde.
// Capaciteit komt uit de laatst bekende gegevens.
type HostView struct {
	ID           int64      `json:"id"`
	Naam         string     `json:"naam"`
	Label        string     `json:"label"`
	Node         string     `json:"node"`
	Adres        string     `json:"adres"`
	TokenID      string     `json:"token_id"`
	Status       string     `json:"status"`
	LaatstGezien *time.Time `json:"laatst_gezien,omitempty"`
	Capaciteit   Capaciteit `json:"capaciteit"`
}

// HostOverview is het antwoord van GET /api/v1/hosts/overview. Totalen telt alleen hosts met status online.
type HostOverview struct {
	Hosts   []HostView `json:"hosts"`
	Totalen Capaciteit `json:"totalen"`
	Online  int        `json:"online"`
	Offline int        `json:"offline"`
}

// HostCheckResult is het antwoord van POST /api/v1/hosts/check.
type HostCheckResult struct {
	Status string   `json:"status"`
	Node   string   `json:"node"`
	Nodes  []string `json:"nodes"`
}

// HistoryPoint is één meetpunt (unix-seconden) met gebruik in procenten (0-100).
type HistoryPoint struct {
	Tijd     int64   `json:"tijd"`
	CPU      float64 `json:"cpu"`
	Geheugen float64 `json:"geheugen"`
	Schijf   float64 `json:"schijf"`
}

// HostHistory is het verloop van het laatste uur. Status is StatusOnline of StatusOffline.
type HostHistory struct {
	Status string         `json:"status"`
	Punten []HistoryPoint `json:"punten"`
}

// RRDPoint is één rij van GET /nodes/{node}/rrddata?timeframe=hour (waarden kunnen ontbreken of null zijn).
type RRDPoint struct {
	Time      int64    `json:"time"`
	CPU       *float64 `json:"cpu"`
	MemUsed   *float64 `json:"memused"`
	MemTotal  *float64 `json:"memtotal"`
	RootUsed  *float64 `json:"rootused"`
	RootTotal *float64 `json:"roottotal"`
}

// CPUInfo: aantal kernen en gebruik in procenten (0-100).
type CPUInfo struct {
	Cores    int     `json:"cores"`
	UsagePct float64 `json:"usage_pct"`
}

// MemInfo: gebruikt en totaal in bytes.
type MemInfo struct {
	Used  uint64 `json:"used"`
	Total uint64 `json:"total"`
}

// StorageInfo: één opslag met gebruikt en totaal in bytes.
type StorageInfo struct {
	Name  string `json:"name"`
	Used  uint64 `json:"used"`
	Total uint64 `json:"total"`
}

// NetIface: netwerkinterface met status ("up"/"down") en ontvangen/verzonden bytes.
type NetIface struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	RxBytes uint64 `json:"rx_bytes"`
	TxBytes uint64 `json:"tx_bytes"`
}

// Snapshot is de capaciteit van de host op één moment (ook opgeslagen als laatst bekende gegevens).
type Snapshot struct {
	CPU     CPUInfo       `json:"cpu"`
	Memory  MemInfo       `json:"memory"`
	Storage []StorageInfo `json:"storage"`
	Network []NetIface    `json:"network"`
}

// HostDetail is HostView plus de capaciteit (live, of laatst bekend bij status "offline").
type HostDetail struct {
	HostView
	CPU     CPUInfo       `json:"cpu"`
	Memory  MemInfo       `json:"memory"`
	Storage []StorageInfo `json:"storage"`
	Network []NetIface    `json:"network"`
}

// Container is een LXC-container: status "running" of "stopped", CPU in procenten, geheugen en schijf in bytes.
// DiskUsed en DiskTotal zijn 0 (en ontbreken in de JSON) als de adapter ze niet levert.
type Container struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Status    string  `json:"status"`
	CPUPct    float64 `json:"cpu_pct"`
	MemUsed   uint64  `json:"mem_used"`
	MemTotal  uint64  `json:"mem_total"`
	DiskUsed  uint64  `json:"disk_used,omitempty"`
	DiskTotal uint64  `json:"disk_total,omitempty"`
}

// FlexInt is een geheel getal dat uit een JSON-getal of een JSON-tekst met cijfers komt. Alles wat geen
// niet-negatief geheel getal is (null, tekst, kommagetal, negatief) wordt 0: Proxmox is hierin niet consequent.
type FlexInt int64

// UnmarshalJSON leest een getal of een getal tussen aanhalingstekens; een afwijking geeft 0 en nooit een fout.
func (f *FlexInt) UnmarshalJSON(b []byte) error {
	s := strings.Trim(strings.TrimSpace(string(b)), `"`)
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < 0 {
		n = 0
	}
	*f = FlexInt(n)
	return nil
}

// Appliance is een downloadbaar template uit de Proxmox-catalogus (GET /nodes/{node}/aplinfo).
// Size is 0 als Proxmox geen grootte meldt.
type Appliance struct {
	Template    string  `json:"template"`
	Package     string  `json:"package"`
	OS          string  `json:"os"`
	Type        string  `json:"type"`
	Version     string  `json:"version"`
	Section     string  `json:"section"`
	Description string  `json:"description"`
	Size        FlexInt `json:"size"`
}

// StorageRow is één rij van GET /nodes/{node}/storage (alleen de velden die we nodig hebben).
type StorageRow struct {
	Storage string  `json:"storage"`
	Active  FlexInt `json:"active"`
	Content string  `json:"content"`
}

// ContentRow is één rij van GET /nodes/{node}/storage/{storage}/content.
type ContentRow struct {
	VolID   string `json:"volid"`
	Content string `json:"content"`
}

// TemplateInfo is een template zoals de API hem toont.
type TemplateInfo struct {
	Naam         string `json:"naam"`
	Versie       string `json:"versie"`
	Omschrijving string `json:"omschrijving"`
	Grootte      int64  `json:"grootte"`
}

// TemplateDownloadInput is de body van POST /api/v1/hosts/{id}/templates/download.
type TemplateDownloadInput struct {
	Template string `json:"template"`
	Storage  string `json:"storage"`
}

// TemplateDownloadResult is het antwoord: Status is TemplateStarted (met TaskID) of TemplateAlreadyPresent (zonder TaskID).
type TemplateDownloadResult struct {
	Status   string `json:"status"`
	TaskID   string `json:"task_id,omitempty"`
	Template string `json:"template"`
	Storage  string `json:"storage"`
}
