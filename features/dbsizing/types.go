package dbsizing

import (
	"errors"
	"fmt"
	"strings"
)

const (
	ModeAuto   = "auto"
	ModeManual = "manual"

	NetDHCP   = "dhcp"
	NetStatic = "static"

	DefaultBridge = "vmbr0"

	SingleHostWarning = "Warning: all nodes are on a single host and are not protected against host failure."
)

// NodeSpec zijn de resources van één node (geheugen in MiB, schijf in GiB).
type NodeSpec struct {
	VCPU     int `json:"vcpu"`
	MemoryMB int `json:"memoryMb"`
	DiskGB   int `json:"diskGb"`
}

// Policy zijn de sizingregels (geheugen in MiB).
type Policy struct {
	ReserveMemoryMB int      `json:"reserveMemoryMb"`
	ReserveCores    int      `json:"reserveCores"`
	Min             NodeSpec `json:"min"`
	Max             NodeSpec `json:"max"`
}

// PolicyInput zijn optionele limieten van de aanvrager; nil = standaardwaarde. Geheugen in GiB.
type PolicyInput struct {
	ReserveCores    *int `json:"reserveCores"`
	ReserveMemoryGb *int `json:"reserveMemoryGb"`
	MinVCPU         *int `json:"minVcpu"`
	MinMemoryGb     *int `json:"minMemoryGb"`
	MinDiskGb       *int `json:"minDiskGb"`
	MaxVCPU         *int `json:"maxVcpu"`
	MaxMemoryGb     *int `json:"maxMemoryGb"`
	MaxDiskGb       *int `json:"maxDiskGb"`
}

// DefaultPolicy is het standaardbeleid.
func DefaultPolicy() Policy {
	return Policy{
		ReserveMemoryMB: 2048,
		ReserveCores:    1,
		Min:             NodeSpec{VCPU: 2, MemoryMB: 4096, DiskGB: 20},
		Max:             NodeSpec{VCPU: 16, MemoryMB: 65536, DiskGB: 1000},
	}
}

// SupportedVersions zijn de ondersteunde YugabyteDB-versies, in configuratievolgorde (een nieuw exemplaar per aanroep).
func SupportedVersions() []string { return []string{"2025.1", "2024.2", "2024.1"} }

// StorageFree is de vrije ruimte van één opslag van de host (totaal min gebruikt, in GiB).
type StorageFree struct {
	Name    string `json:"name"`
	AvailGB int64  `json:"availGb"`
}

// HostCapacity is wat de Core-host nog heeft: kernen, vrij geheugen (MiB) en vrije opslag.
type HostCapacity struct {
	Cores     int           `json:"cores"`
	MemFreeMB int64         `json:"memFreeMb"`
	Storages  []StorageFree `json:"storages"`
}

// NetworkInput is de netwerkkeuze; bij static één CIDR per node (bv. 10.0.0.5/24).
type NetworkInput struct {
	Bridge  string   `json:"bridge"`
	Mode    string   `json:"mode"`
	IPs     []string `json:"ips"`
	Gateway string   `json:"gateway"`
}

// ProposalInput is de body van POST .../sizing/proposal. Host is het Core-host-ID (0 = eerste host).
type ProposalInput struct {
	Nodes     int          `json:"nodes"`
	Mode      string       `json:"mode"`
	Resources *NodeSpec    `json:"resources"`
	Storage   string       `json:"storage"`
	Network   NetworkInput `json:"network"`
	Policy    *PolicyInput `json:"policy"`
	Host      int64        `json:"host"`
}

// Proposal is het voorstel; er wordt niets geïnstalleerd.
type Proposal struct {
	Nodes             int          `json:"nodes"`
	ReplicationFactor int          `json:"replicationFactor"`
	Mode              string       `json:"mode"`
	PerNode           NodeSpec     `json:"perNode"`
	Storage           string       `json:"storage"`
	Network           NetworkInput `json:"network"`
	Warnings          []string     `json:"warnings"`
	Host              HostCapacity `json:"host"`
}

// SizingError is een spec-fout met een preciezere melding (Msg bevat de spec-tekst niet).
type SizingError struct {
	Base error
	Msg  string
}

func (e *SizingError) Error() string        { return e.Msg }
func (e *SizingError) Is(target error) bool { return target == e.Base }

// CapacityError zegt welke resource tekortschiet en met hoeveel; More bevat de overige tekorten.
type CapacityError struct {
	Resource string // cpu | memory | disk
	Short    int64
	Unit     string // vCPU | MiB | GiB
	Need     int64
	Have     int64
	More     []*CapacityError
}

// line is één tekort als zin, bv. "Not enough memory: 3 GiB short" (MiB wordt naar boven afgerond naar GiB).
func (e *CapacityError) line() string {
	short, unit := e.Short, e.Unit
	if unit == "MiB" {
		short, unit = (short+1023)/1024, "GiB"
	}
	return fmt.Sprintf("Not enough %s: %d %s short", e.Resource, short, unit)
}

func (e *CapacityError) Error() string {
	parts := []string{e.line()}
	for _, m := range e.More {
		parts = append(parts, m.line())
	}
	return strings.Join(parts, "; ")
}

func (e *CapacityError) Is(target error) bool { return errors.Is(ErrInsufficientCapacity, target) }
