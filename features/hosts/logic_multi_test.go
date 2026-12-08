package hosts

import (
	"strings"
	"testing"
)

func TestValidateNewHostLabelAndDuplicateName(t *testing.T) {
	existing := []Host{{ID: 1, Name: "PVE1"}}
	in := goodInput()
	if f := ValidateNewHost(in, existing); f["naam"] == "" || len(f) != 1 {
		t.Fatalf("dubbele naam hoofdletterongevoelig: %v", f)
	}
	in.Naam = "pve2"
	in.Label = strings.Repeat("x", 51)
	if f := ValidateNewHost(in, existing); f["label"] == "" || len(f) != 1 {
		t.Fatalf("label te lang: %v", f)
	}
	in.Label = strings.Repeat("x", 50)
	if f := ValidateNewHost(in, existing); f == nil || len(f) != 0 {
		t.Fatalf("geldig: %v", f)
	}
	if f := ValidateNewHost(HostInput{}, existing); len(f) != 4 {
		t.Fatalf("lege velden: %v", f)
	}
}

func TestResolveNode(t *testing.T) {
	cases := []struct {
		nodes   []string
		wanted  string
		node    string
		wantMsg bool
	}{
		{[]string{"pve1", "pve2"}, "", "pve1", false},
		{[]string{"pve1", "pve2"}, " pve2 ", "pve2", false},
		{[]string{"pve1", "pve2"}, "pve3", "", true},
		{nil, "x", "x", false},
		{nil, "", "", false},
	}
	for _, c := range cases {
		node, msg := ResolveNode(c.nodes, c.wanted)
		if node != c.node || (msg != "") != c.wantMsg {
			t.Errorf("%v %q: %q %q", c.nodes, c.wanted, node, msg)
		}
	}
}

func TestCapacityOfSnapshot(t *testing.T) {
	c := CapacityOf(SampleSnapshot())
	if c.CPU != (Resource{Totaal: 8, Gebruikt: 1, Vrij: 7}) {
		t.Fatalf("cpu %+v", c.CPU)
	}
	if c.Geheugen != (Resource{Totaal: 16 << 30, Gebruikt: 4 << 30, Vrij: 12 << 30}) {
		t.Fatalf("geheugen %+v", c.Geheugen)
	}
	if c.Schijf != (Resource{Totaal: 100 << 30, Gebruikt: 20 << 30, Vrij: 80 << 30}) {
		t.Fatalf("schijf %+v", c.Schijf)
	}
	if z := CapacityOf(Snapshot{}); z.CPU.Vrij != 0 || z.Schijf.Vrij != 0 {
		t.Fatalf("leeg %+v", z)
	}
}

func TestBuildOverviewSortsOfflineFirstAndSumsOnlineOnly(t *testing.T) {
	cap1 := CapacityOf(SampleSnapshot())
	views := []HostView{
		{ID: 1, Naam: "beta", Status: "online", Capaciteit: cap1},
		{ID: 2, Naam: "Alfa", Status: "offline", Capaciteit: cap1},
		{ID: 3, Naam: "Gamma", Status: "online", Capaciteit: cap1},
	}
	o := BuildOverview(views)
	if o.Hosts[0].ID != 2 || o.Hosts[1].ID != 1 || o.Hosts[2].ID != 3 {
		t.Fatalf("volgorde %+v", o.Hosts)
	}
	if o.Online != 2 || o.Offline != 1 || o.Totalen.CPU.Totaal != 16 || o.Totalen.Geheugen.Vrij != 24<<30 || o.Totalen.Schijf.Gebruikt != 40<<30 {
		t.Fatalf("totalen %+v", o)
	}
	if views[0].ID != 1 {
		t.Fatal("invoer mag niet worden gewijzigd")
	}
	if e := BuildOverview(nil); e.Hosts == nil || len(e.Hosts) != 0 {
		t.Fatalf("leeg %+v", e)
	}
}

func TestHistoryFromRRD(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	got := HistoryFromRRD([]RRDPoint{
		{Time: 120, CPU: f(0.5), MemUsed: f(1), MemTotal: f(4), RootUsed: f(1), RootTotal: f(3)},
		{Time: 60, CPU: nil, MemUsed: f(1), MemTotal: f(0)},
		{Time: 0, CPU: f(0.9)},
		{Time: 180, CPU: f(1.7)},
	})
	if len(got) != 3 || got[0].Tijd != 60 || got[1].Tijd != 120 || got[2].Tijd != 180 {
		t.Fatalf("%+v", got)
	}
	if got[0].CPU != 0 || got[0].Geheugen != 0 {
		t.Fatalf("ontbrekend %+v", got[0])
	}
	if got[1].CPU != 50 || got[1].Geheugen != 25 || got[1].Schijf != 33.3 {
		t.Fatalf("omrekening %+v", got[1])
	}
	if got[2].CPU != 100 {
		t.Fatalf("begrenzing %+v", got[2])
	}
	if e := HistoryFromRRD(nil); e == nil {
		t.Fatal("nooit nil")
	}
}

func TestInUseErrorIsHostInUseAndListsApps(t *testing.T) {
	var err error = InUseError{Apps: []string{"module a", "cluster b"}}
	code, text, _ := SplitError(409, err.Error())
	if code != "host_in_gebruik" || !strings.Contains(text, "module a, cluster b") {
		t.Fatalf("%q %q", code, text)
	}
}
