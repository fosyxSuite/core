package hosts

import (
	"bytes"
	"context"
	"errors"
)

// SampleNodes zijn de nodes van de FakeAdapter; de eerste is de standaardnode.
var SampleNodes = []string{"pve1", "pve2"}

// Nodes geeft SampleNodes, of CheckE als die gezet is.
func (f *FakeAdapter) Nodes(_ context.Context, c Conn) ([]string, error) {
	f.note(c)
	if f.CheckE != nil {
		return nil, f.CheckE
	}
	return append([]string(nil), SampleNodes...), nil
}

// History geeft SampleHistory, of een fout als CapE gezet is (host offline).
func (f *FakeAdapter) History(_ context.Context, c Conn) ([]HistoryPoint, error) {
	f.note(c)
	if f.CapE != nil {
		return nil, f.CapE
	}
	return SampleHistory(), nil
}

// SampleHistory zijn vaste meetpunten (3 minuten) voor tests en de nep-Proxmox.
func SampleHistory() []HistoryPoint {
	return []HistoryPoint{
		{Tijd: 1000, CPU: 10, Geheugen: 25, Schijf: 20},
		{Tijd: 1060, CPU: 12.5, Geheugen: 26, Schijf: 20},
		{Tijd: 1120, CPU: 30, Geheugen: 27.5, Schijf: 20},
	}
}

// SampleContainers zijn twee vaste containers voor de nep-Proxmox (testmodus).
func SampleContainers() []Container {
	return []Container{
		{ID: 101, Name: "fosyx-db", Status: "running", CPUPct: 3.5, MemUsed: 512 << 20, MemTotal: 2 << 30},
		{ID: 102, Name: "fosyx-log", Status: "stopped", MemTotal: 1 << 30},
	}
}

// RuntimeForApp is RuntimeFromEnv plus de InUse-hook. Met PROXMOX_FAKE=1 (alleen testmodus) is de adapter een
// FakeAdapter met vaste gegevens en een vaste sleutel als HOSTS_TOKEN_KEY ontbreekt.
func RuntimeForApp(getenv func(string) string, inUse func(ctx context.Context, hostID int64) ([]string, error)) Runtime {
	rt := RuntimeFromEnv(getenv)
	if getenv("PROXMOX_FAKE") == "1" {
		rt.Adapter = &FakeAdapter{Snap: SampleSnapshot(), Conts: SampleContainers()}
		if len(rt.Key) == 0 {
			rt.Key = bytes.Repeat([]byte{7}, 32)
		}
	}
	rt.InUse = inUse
	return rt
}

var (
	_ NodeLister     = (*FakeAdapter)(nil)
	_ HistoryAdapter = (*FakeAdapter)(nil)
	_                = errors.New
)
