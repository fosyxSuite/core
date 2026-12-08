package settings

import "context"

const (
	EditionCommunity  = "community"
	EditionEnterprise = "enterprise"
	ModuleStorage     = "FosyxStorage"
	ModuleLog         = "FosyxLog"
)

// Settings zijn de platform-instellingen (één rij).
type Settings struct {
	LocalStorage bool   `json:"local_storage"`
	LocalLogging bool   `json:"local_logging"`
	Edition      string `json:"edition"`
}

// Input is de PUT-body; ontbrekende velden (nil) blijven ongewijzigd.
type Input struct {
	LocalStorage *bool   `json:"local_storage"`
	LocalLogging *bool   `json:"local_logging"`
	Edition      *string `json:"edition"`
}

// Decision is de uitkomst van Plan: de nieuwe instellingen en of eerst overgezet moet worden.
type Decision struct {
	Next     Settings
	NeedMove bool
}

// PlanError is een fout met HTTP-status (400 of 409).
type PlanError struct {
	Status int
	Msg    string
}

func (e *PlanError) Error() string { return e.Msg }

// Mover zet opslag en logs over naar FosyxStorage en FosyxLog.
type Mover interface {
	Move(ctx context.Context, from, to Settings) error
}

// InstalledModules geeft de geïnstalleerde modules; sleutels zijn naam in kleine letters (bv. "fosyxlog").
type InstalledModules interface {
	Installed(ctx context.Context) (map[string]bool, error)
}

// Repo bewaart de ene instellingenrij.
type Repo interface {
	Load(ctx context.Context) (Settings, error)
	Save(ctx context.Context, s Settings) error
}

// Defaults zijn de instellingen van een nieuwe installatie.
func Defaults() Settings {
	return Settings{LocalStorage: true, LocalLogging: true, Edition: EditionCommunity}
}
