package settings

import "strings"

// ValidateInput controleert de invoer. Alleen een edition-waarde kan hier fout zijn (typen zijn al door
// platform.ReadJSON gecontroleerd): edition (indien gezet) moet "community" of "enterprise" zijn, exact.
// Anders return &PlanError{Status: 400, Msg: "edition moet community of enterprise zijn"}. Anders nil.
func ValidateInput(in Input) *PlanError {
	if in.Edition != nil && *in.Edition != EditionCommunity && *in.Edition != EditionEnterprise {
		return &PlanError{Status: 400, Msg: "edition moet community of enterprise zijn"}
	}
	return nil
}

// Plan beslist wat een PUT doet; wijzigt niets zelf. installed heeft sleutels in kleine letters.
// Stappen: (1) eff = *in.Edition als gezet, anders cur.Edition.
// (2) eff == enterprise en cur.Edition == community (overstap): missing = MissingModules(installed, true, true);
//
//	niet leeg -> &PlanError{409, MissingMessage(missing)}. Anders Decision{Next: {LocalStorage:false,
//	LocalLogging:false, Edition:enterprise}, NeedMove:true} (ingevulde local_*-vinkjes met true -> 409
//	"alleen in community-modus mogelijk"; false is prima).
//
// (3) eff == enterprise en cur is enterprise: local_storage of local_logging = true in de input ->
//
//	&PlanError{409, "alleen in community-modus mogelijk"}; anders Next = cur, NeedMove false.
//
// (4) eff == community: pas de ingevulde vinkjes toe op cur; een vinkje dat van true naar false gaat vereist de
//
//	module (MissingModules(installed, ls_uit, log_uit)); ontbreekt er één -> &PlanError{409, MissingMessage(..)}.
//	Next.Edition = community, NeedMove false.
//
// Bij elke fout verandert er niets.
func Plan(cur Settings, in Input, installed map[string]bool) (Decision, *PlanError) {
	if pe := ValidateInput(in); pe != nil {
		return Decision{}, pe
	}

	eff := cur.Edition
	if in.Edition != nil {
		eff = *in.Edition
	}

	switch {
	case eff == EditionEnterprise && cur.Edition != EditionEnterprise:
		missing := MissingModules(installed, true, true)
		if len(missing) > 0 {
			return Decision{}, &PlanError{Status: 409, Msg: MissingMessage(missing)}
		}
		if (in.LocalStorage != nil && *in.LocalStorage) || (in.LocalLogging != nil && *in.LocalLogging) {
			return Decision{}, &PlanError{Status: 409, Msg: "alleen in community-modus mogelijk"}
		}
		return Decision{
			Next:     Settings{LocalStorage: false, LocalLogging: false, Edition: EditionEnterprise},
			NeedMove: true,
		}, nil

	case eff == EditionEnterprise:
		if (in.LocalStorage != nil && *in.LocalStorage) || (in.LocalLogging != nil && *in.LocalLogging) {
			return Decision{}, &PlanError{Status: 409, Msg: "alleen in community-modus mogelijk"}
		}
		return Decision{Next: cur, NeedMove: false}, nil

	case eff == EditionCommunity:
		next := cur
		var needStorage, needLog bool
		if in.LocalStorage != nil {
			if cur.LocalStorage && !*in.LocalStorage {
				needStorage = true
			}
			next.LocalStorage = *in.LocalStorage
		}
		if in.LocalLogging != nil {
			if cur.LocalLogging && !*in.LocalLogging {
				needLog = true
			}
			next.LocalLogging = *in.LocalLogging
		}
		missing := MissingModules(installed, needStorage, needLog)
		if len(missing) > 0 {
			return Decision{}, &PlanError{Status: 409, Msg: MissingMessage(missing)}
		}
		next.Edition = EditionCommunity
		return Decision{Next: next, NeedMove: false}, nil

	default:
		return Decision{}, &PlanError{Status: 400, Msg: "onbekende edition"}
	}
}

// MissingModules geeft de namen (ModuleStorage eerst, dan ModuleLog) van de gevraagde modules die niet in
// installed staan (sleutel = strings.ToLower(naam)). needStorage/needLog bepalen welke gevraagd worden. Nooit nil.
func MissingModules(installed map[string]bool, needStorage, needLog bool) []string {
	missing := []string{}
	if needStorage && !installed[strings.ToLower(ModuleStorage)] {
		missing = append(missing, ModuleStorage)
	}
	if needLog && !installed[strings.ToLower(ModuleLog)] {
		missing = append(missing, ModuleLog)
	}
	return missing
}

// MissingMessage maakt de melding: één module "FosyxLog ontbreekt"; meerdere "FosyxStorage en FosyxLog ontbreken";
// lege lijst: "".
func MissingMessage(missing []string) string {
	switch len(missing) {
	case 0:
		return ""
	case 1:
		return missing[0] + " ontbreekt"
	default:
		return strings.Join(missing[:len(missing)-1], ", ") + " en " + missing[len(missing)-1] + " ontbreken"
	}
}

// NodesFor geeft het aantal nodes: community altijd 1; enterprise requested, minimaal 1.
func NodesFor(edition string, requested int) int {
	if edition != EditionEnterprise {
		return 1
	}
	if requested < 1 {
		return 1
	}
	return requested
}
