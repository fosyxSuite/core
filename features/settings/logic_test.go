package settings

import (
	"reflect"
	"testing"
)

func bp(b bool) *bool     { return &b }
func sp(s string) *string { return &s }

var both = map[string]bool{"fosyxstorage": true, "fosyxlog": true}

func TestValidateInput(t *testing.T) {
	cases := []struct {
		name string
		in   Input
		bad  bool
	}{
		{"leeg", Input{}, false},
		{"community", Input{Edition: sp("community")}, false},
		{"enterprise", Input{Edition: sp("enterprise")}, false},
		{"gold", Input{Edition: sp("gold")}, true},
		{"leeg edition", Input{Edition: sp("")}, true},
	}
	for _, c := range cases {
		pe := ValidateInput(c.in)
		if (pe != nil) != c.bad || (pe != nil && pe.Status != 400) {
			t.Errorf("%s: %v", c.name, pe)
		}
	}
}

func TestPlan(t *testing.T) {
	com := Defaults()
	ent := Settings{Edition: EditionEnterprise}
	cases := []struct {
		name   string
		cur    Settings
		in     Input
		inst   map[string]bool
		status int
		msg    string
		next   Settings
		move   bool
	}{
		{"opslag uit met module", com, Input{LocalStorage: bp(false)}, both, 0, "", Settings{false, true, "community"}, false},
		{"log uit met module", com, Input{LocalLogging: bp(false)}, both, 0, "", Settings{true, false, "community"}, false},
		{"opslag uit zonder module", com, Input{LocalStorage: bp(false)}, nil, 409, "FosyxStorage ontbreekt", com, false},
		{"log uit zonder module", com, Input{LocalLogging: bp(false)}, nil, 409, "FosyxLog ontbreekt", com, false},
		{"alleen true blijft zonder module", com, Input{LocalStorage: bp(true)}, nil, 0, "", com, false},
		{"enterprise zonder log", com, Input{Edition: sp("enterprise")}, map[string]bool{"fosyxstorage": true}, 409, "FosyxLog ontbreekt", com, false},
		{"enterprise zonder beide", com, Input{Edition: sp("enterprise")}, nil, 409, "FosyxStorage en FosyxLog ontbreken", com, false},
		{"enterprise met beide", com, Input{Edition: sp("enterprise")}, both, 0, "", ent, true},
		{"enterprise: opslag true", ent, Input{LocalStorage: bp(true)}, both, 409, "alleen in community-modus mogelijk", ent, false},
		{"enterprise: log true", ent, Input{LocalLogging: bp(true)}, both, 409, "alleen in community-modus mogelijk", ent, false},
		{"enterprise: false is prima", ent, Input{LocalLogging: bp(false)}, both, 0, "", ent, false},
	}
	for _, c := range cases {
		d, pe := Plan(c.cur, c.in, c.inst)
		if c.status != 0 {
			if pe == nil || pe.Status != c.status || pe.Msg != c.msg {
				t.Errorf("%s: fout %v", c.name, pe)
			}
			continue
		}
		if pe != nil || d.Next != c.next || d.NeedMove != c.move {
			t.Errorf("%s: %v %+v", c.name, pe, d)
		}
	}
}

func TestMissingModules(t *testing.T) {
	if got := MissingModules(nil, true, true); !reflect.DeepEqual(got, []string{ModuleStorage, ModuleLog}) {
		t.Errorf("%v", got)
	}
	if got := MissingModules(map[string]bool{"fosyxstorage": true}, true, true); !reflect.DeepEqual(got, []string{ModuleLog}) {
		t.Errorf("%v", got)
	}
	if got := MissingModules(nil, false, false); got == nil || len(got) != 0 {
		t.Errorf("%#v", got)
	}
}

func TestMissingMessage(t *testing.T) {
	if MissingMessage(nil) != "" || MissingMessage([]string{ModuleLog}) != "FosyxLog ontbreekt" ||
		MissingMessage([]string{ModuleStorage, ModuleLog}) != "FosyxStorage en FosyxLog ontbreken" {
		t.Error("onjuiste melding")
	}
}

func TestNodesFor(t *testing.T) {
	if NodesFor("community", 5) != 1 || NodesFor("community", 0) != 1 || NodesFor("enterprise", 3) != 3 || NodesFor("enterprise", 0) != 1 {
		t.Error("onjuist aantal nodes")
	}
}
