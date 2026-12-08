package hosts

import (
	"context"
	"sync"
)

// DownloadCall is één aanroep van FakeAdapter.DownloadTemplate.
type DownloadCall struct{ Storage, Template string }

// FakeAdapter is de nep-Adapter voor tests en ontwikkeling zonder Proxmox-host.
type FakeAdapter struct {
	mu      sync.Mutex
	Snap    Snapshot
	Conts   []Container
	CheckE  error // fout van Check
	CapE    error // fout van Capacity
	ContE   error // fout van Containers
	LastCon Conn  // laatste verbinding waarmee de adapter is aangeroepen
	Calls   int   // aantal aanroepen (alle methodes)

	Apps       []Appliance         // antwoord van Appliances
	TplStor    []string            // antwoord van TemplateStorages
	TplPresent map[string][]string // opslag -> volume-ID's die StorageTemplates geeft
	UPID       string              // taak-id van DownloadTemplate (standaard UPID:pve:0001:download)
	AppsE      error               // fout van Appliances
	TplStorE   error               // fout van TemplateStorages
	TplListE   error               // fout van StorageTemplates
	DownE      error               // fout van DownloadTemplate
	Downloads  []DownloadCall      // gelukte DownloadTemplate-aanroepen, in volgorde
}

// SampleSnapshot is een vaste, realistische capaciteit voor tests.
func SampleSnapshot() Snapshot {
	return Snapshot{
		CPU:     CPUInfo{Cores: 8, UsagePct: 12.5},
		Memory:  MemInfo{Used: 4 << 30, Total: 16 << 30},
		Storage: []StorageInfo{{Name: "local", Used: 20 << 30, Total: 100 << 30}},
		Network: []NetIface{{Name: "vmbr0", Status: "up", RxBytes: 1000, TxBytes: 2000}},
	}
}

func (f *FakeAdapter) note(c Conn) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.LastCon = c
	f.Calls++
}

// Check geeft CheckE.
func (f *FakeAdapter) Check(_ context.Context, c Conn) error {
	f.note(c)
	return f.CheckE
}

// Capacity geeft Snap of CapE.
func (f *FakeAdapter) Capacity(_ context.Context, c Conn) (Snapshot, error) {
	f.note(c)
	if f.CapE != nil {
		return Snapshot{}, f.CapE
	}
	return f.Snap, nil
}

// Containers geeft Conts of ContE.
func (f *FakeAdapter) Containers(_ context.Context, c Conn) ([]Container, error) {
	f.note(c)
	if f.ContE != nil {
		return nil, f.ContE
	}
	return f.Conts, nil
}

// Appliances geeft een kopie van Apps of AppsE.
func (f *FakeAdapter) Appliances(_ context.Context, c Conn) ([]Appliance, error) {
	f.note(c)
	if f.AppsE != nil {
		return nil, f.AppsE
	}
	return append([]Appliance(nil), f.Apps...), nil
}

// TemplateStorages geeft een kopie van TplStor of TplStorE.
func (f *FakeAdapter) TemplateStorages(_ context.Context, c Conn) ([]string, error) {
	f.note(c)
	if f.TplStorE != nil {
		return nil, f.TplStorE
	}
	return append([]string(nil), f.TplStor...), nil
}

// StorageTemplates geeft de volume-ID's van TplPresent[storage] of TplListE.
func (f *FakeAdapter) StorageTemplates(_ context.Context, c Conn, storage string) ([]string, error) {
	f.note(c)
	if f.TplListE != nil {
		return nil, f.TplListE
	}
	return append([]string(nil), f.TplPresent[storage]...), nil
}

// DownloadTemplate noteert de aanroep in Downloads en geeft UPID, of DownE (dan wordt niets genoteerd).
func (f *FakeAdapter) DownloadTemplate(_ context.Context, c Conn, storage, template string) (string, error) {
	f.note(c)
	if f.DownE != nil {
		return "", f.DownE
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Downloads = append(f.Downloads, DownloadCall{Storage: storage, Template: template})
	if f.UPID == "" {
		return "UPID:pve:0001:download", nil
	}
	return f.UPID, nil
}

var _ Adapter = (*FakeAdapter)(nil)
