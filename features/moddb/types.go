package moddb

import "errors"

// Statussen van een ModuleDatabase.
const (
	StatusInstalleren = "installeren"
	StatusActief      = "actief"
	StatusBewaard     = "bewaard"
)

// Acties bij het verwijderen van een module.
const (
	ActionKeep   = "bewaren"
	ActionDelete = "verwijderen"
)

// Besluiten van DecideEnsure.
const (
	ModeCreate = "create"
	ModeReuse  = "reuse"
)

// Vaste instellingen.
const (
	DBPrefix       = "fosyx_"
	PasswordLength = 40
	MaxIdentLen    = 63
)

// ErrObjectExists meldt dat een database of rol al bestaat (PostgreSQL-codes 42710 en 42P04). SQLAdmin geeft hem terug.
var ErrObjectExists = errors.New("moddb: object bestaat al")

// DatabaseView is het antwoord van POST: nooit een wachtwoord of DSN.
type DatabaseView struct {
	Module   string `json:"module"`
	Database string `json:"database"`
	Role     string `json:"role"`
	Status   string `json:"status"`
}

// PlanStep is één SQL-opdracht met de opdracht die hem ongedaan maakt (leeg = niets terug te draaien).
type PlanStep struct {
	SQL  string
	Undo string
}

// ToView zet een record om naar het antwoordtype (zonder geheimen).
func ToView(r ModuleDatabase) DatabaseView {
	return DatabaseView{Module: r.Module, Database: r.DBName, Role: r.RoleName, Status: r.Status}
}
