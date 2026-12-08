package installs

import (
	"context"
	"sync"

	"fosyx-platform/features/hosts"
)

// Provisioner is de Proxmox-laag voor de levenscyclus van één LXC-container. Fouten: hosts.ErrTokenInvalid (token
// geweigerd), hosts.ErrHostUnreachable (geen verbinding), andere fouten zijn gewone fouten met uitleg.
type Provisioner interface {
	// Create maakt de container (nog niet gestart) en geeft het vmid. Is het vmid al toegewezen toen het misging,
	// dan wordt dat vmid ÓÓK bij de fout teruggegeven, zodat de aanroeper kan opruimen; anders 0.
	Create(ctx context.Context, c hosts.Conn, spec ProvisionSpec) (int64, error)
	// Install stelt de containerconfiguratie van de module af.
	Install(ctx context.Context, c hosts.Conn, vmid int64, spec ProvisionSpec) error
	// Start start de container en wacht tot Proxmox klaar is.
	Start(ctx context.Context, c hosts.Conn, vmid int64) error
	// Address geeft het basisadres van de module, bv. http://10.0.0.5:8080 (fout zolang er nog geen IP-adres is).
	Address(ctx context.Context, c hosts.Conn, vmid int64) (string, error)
	// Delete stopt en verwijdert de container; een container die niet bestaat is geen fout.
	Delete(ctx context.Context, c hosts.Conn, vmid int64) error
}

// FakeProvisioner is de nep-Provisioner voor tests en ontwikkeling zonder Proxmox.
type FakeProvisioner struct {
	mu         sync.Mutex
	VMID       int64  // vmid dat Create teruggeeft
	Addr       string // antwoord van Address
	CreateE    error
	InstallE   error
	StartE     error
	AddressE   error
	DeleteE    error
	ErrAfterID bool              // Create geeft bij CreateE ook VMID terug (vmid was al toegewezen)
	OnCall     func(call string) // wordt aangeroepen bij elke methode, met de naam in kleine letters
	calls      []string          // volgorde van de aanroepen
	deleted    []int64           // vmid's die Delete verwijderde
	Spec       ProvisionSpec     // laatste spec die Create kreeg
}

func (f *FakeProvisioner) note(call string) {
	f.mu.Lock()
	f.calls = append(f.calls, call)
	hook := f.OnCall
	f.mu.Unlock()
	if hook != nil {
		hook(call)
	}
}

// Calls geeft de namen van alle aanroepen in volgorde (create, install, start, address, delete).
func (f *FakeProvisioner) Calls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string{}, f.calls...)
}

// DeletedVMIDs geeft de vmid's die met succes verwijderd zijn.
func (f *FakeProvisioner) DeletedVMIDs() []int64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]int64{}, f.deleted...)
}

func (f *FakeProvisioner) Create(_ context.Context, _ hosts.Conn, spec ProvisionSpec) (int64, error) {
	f.note("create")
	f.mu.Lock()
	f.Spec = spec
	f.mu.Unlock()
	if f.CreateE != nil {
		if f.ErrAfterID {
			return f.VMID, f.CreateE
		}
		return 0, f.CreateE
	}
	return f.VMID, nil
}

func (f *FakeProvisioner) Install(_ context.Context, _ hosts.Conn, _ int64, _ ProvisionSpec) error {
	f.note("install")
	return f.InstallE
}

func (f *FakeProvisioner) Start(_ context.Context, _ hosts.Conn, _ int64) error {
	f.note("start")
	return f.StartE
}

func (f *FakeProvisioner) Address(_ context.Context, _ hosts.Conn, _ int64) (string, error) {
	f.note("address")
	if f.AddressE != nil {
		return "", f.AddressE
	}
	return f.Addr, nil
}

func (f *FakeProvisioner) Delete(_ context.Context, _ hosts.Conn, vmid int64) error {
	f.note("delete")
	if f.DeleteE != nil {
		return f.DeleteE
	}
	f.mu.Lock()
	f.deleted = append(f.deleted, vmid)
	f.mu.Unlock()
	return nil
}

var _ Provisioner = (*FakeProvisioner)(nil)
