package main

import (
	"fmt"
	"strings"
)

// OpStepState is één stap van een operatie zoals GET /api/v1/operations/{id} die geeft.
type OpStepState struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	LastLog string `json:"lastLog"`
}

// OpState is het antwoord van GET /api/v1/operations/{id}.
type OpState struct {
	ID     string        `json:"id"`
	Status string        `json:"status"`
	Reason string        `json:"reason"`
	Steps  []OpStepState `json:"steps"`
}

// PVECT is een LXC-container zoals Proxmox die in GET /nodes/{node}/lxc geeft (vmid is een getal).
type PVECT struct {
	VMID   int    `json:"vmid"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

// IsAcceptName: true als name met "dt-accept-" BEGINT (hoofdlettergevoelig, exact voorvoegsel met streepje)
// en er nog iets achter staat.
func IsAcceptName(name string) bool {
	return strings.HasPrefix(name, AcceptPrefix) && len(name) > len(AcceptPrefix)
}

// PickAcceptContainers geeft alleen de containers waarvoor IsAcceptName(ct.Name) geldt, in dezelfde volgorde.
// Nooit nil: lege uitkomst is een lege slice.
func PickAcceptContainers(all []PVECT) []PVECT {
	out := []PVECT{}
	for _, ct := range all {
		if IsAcceptName(ct.Name) {
			out = append(out, ct)
		}
	}
	return out
}

// OperationVerdict beoordeelt een operatie (statussen hoofdletterongevoelig).
// DONE: (true, nil). FAILED: (true, err) met tekst `operatie FAILED, stap "<naam>" mislukt: <reden>`.
// Alle andere statussen (PENDING, RUNNING, ...): (false, nil).
func OperationVerdict(op OpState) (done bool, err error) {
	switch {
	case strings.EqualFold(op.Status, "DONE"):
		return true, nil
	case strings.EqualFold(op.Status, "FAILED"):
		name, last := "onbekend", ""
		for _, st := range op.Steps {
			if strings.EqualFold(st.Status, "FAILED") {
				name, last = st.Name, st.LastLog
				break
			}
		}
		reason := op.Reason
		if reason == "" {
			reason = last
		}
		if reason == "" {
			reason = "onbekende reden"
		}
		return true, fmt.Errorf("operatie FAILED, stap %q mislukt: %s", name, reason)
	}
	return false, nil
}
