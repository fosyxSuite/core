package dbinstall

import (
	"errors"
	"strings"
	"testing"

	"fosyx-platform/features/hosts"
)

func TestReplicationFactor(t *testing.T) {
	for n, want := range map[int]int{1: 1, 3: 3, 5: 3} {
		if rf, err := ReplicationFactor(n); err != nil || rf != want {
			t.Errorf("nodes %d: %d %v", n, rf, err)
		}
	}
	for _, n := range []int{-1, 0, 2} {
		if _, err := ReplicationFactor(n); !errors.Is(err, ErrNodeCount) {
			t.Errorf("nodes %d: %v", n, err)
		}
	}
}

func TestPrepareInputFillsDefaultsAndTrims(t *testing.T) {
	in, f := PrepareInput(ClusterInput{Host: 1, Name: "  CRM-db ", Nodes: 3, IdempotencyKey: " k "})
	if len(f) != 0 {
		t.Fatalf("fouten: %v", f)
	}
	if in.Name != "CRM-db" || in.IdempotencyKey != "k" || in.Version != DefaultVersion || in.Storage != DefaultStorage ||
		in.Bridge != DefaultBridge || in.VCPU != DefaultVCPU || in.MemoryMB != DefaultMemoryMB || in.DiskGB != DefaultDiskGB ||
		in.Database != "crm_db" || in.User != "crm_db_app" {
		t.Fatalf("%+v", in)
	}
	kept, f := PrepareInput(ClusterInput{Host: 1, Name: "x", Nodes: 1, Version: "2024.2", VCPU: 4, Database: "d", User: "u"})
	if len(f) != 0 || kept.Version != "2024.2" || kept.VCPU != 4 || kept.Database != "d" || kept.User != "u" {
		t.Fatalf("%+v %v", kept, f)
	}
}

func TestPrepareInputRejectsInvalidRequestsPerField(t *testing.T) {
	cases := []struct {
		name string
		in   ClusterInput
		key  string
	}{
		{"lege naam", ClusterInput{Host: 1, Name: "", Nodes: 1}, "naam"},
		{"spatie in naam", ClusterInput{Host: 1, Name: "a b", Nodes: 1}, "naam"},
		{"streepje vooraan", ClusterInput{Host: 1, Name: "-x", Nodes: 1}, "naam"},
		{"geen host", ClusterInput{Host: 0, Name: "x", Nodes: 1}, "host"},
		{"nul nodes", ClusterInput{Host: 1, Name: "x", Nodes: 0}, "nodes"},
		{"negatieve nodes", ClusterInput{Host: 1, Name: "x", Nodes: -2}, "nodes"},
		{"twee nodes", ClusterInput{Host: 1, Name: "x", Nodes: 2}, "nodes"},
		{"ips tellen niet", ClusterInput{Host: 1, Name: "x", Nodes: 3, IPs: []string{"10.0.0.1/24", "10.0.0.2/24"}}, "ips"},
	}
	for _, c := range cases {
		if _, f := PrepareInput(c.in); f[c.key] == "" {
			t.Errorf("%s: geen fout voor %q: %v", c.name, c.key, f)
		}
	}
}

func TestChooseTemplatePicksNewestLocalDebian12AndDownloadsNothing(t *testing.T) {
	locals := []string{
		"local:vztmpl/debian-11-standard_11.7-1_amd64.tar.zst",
		"local:vztmpl/debian-12-standard_12.9-1_amd64.tar.zst",
		"local:vztmpl/debian-12-standard_12.10-1_amd64.tar.zst",
		"local:vztmpl/ubuntu-24.04-standard_24.04-2_amd64.tar.zst",
	}
	apps := []hosts.Appliance{{Template: "debian-12-standard_12.12-1_amd64.tar.zst"}}
	got, err := ChooseTemplate("", locals, apps, []string{"local"})
	if err != nil || got.Download || got.VolID != "local:vztmpl/debian-12-standard_12.10-1_amd64.tar.zst" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestChooseTemplateDownloadsNewestApplianceWhenNoneIsLocal(t *testing.T) {
	apps := []hosts.Appliance{
		{Template: "debian-12-standard_12.7-1_amd64.tar.zst"},
		{Template: "debian-12-standard_12.12-1_amd64.tar.zst"},
		{Template: "ubuntu-24.04-standard_24.04-2_amd64.tar.zst"},
	}
	got, err := ChooseTemplate("", nil, apps, []string{"zfs", "local"})
	file := "debian-12-standard_12.12-1_amd64.tar.zst"
	if err != nil || !got.Download || got.Storage != "local" || got.File != file || got.VolID != "local:vztmpl/"+file {
		t.Fatalf("%+v %v", got, err)
	}
	got, err = ChooseTemplate("", nil, apps, []string{"zfs"})
	if err != nil || got.Storage != "zfs" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestChooseTemplateErrorsAreReadable(t *testing.T) {
	apps := []hosts.Appliance{{Template: "debian-12-standard_12.7-1_amd64.tar.zst"}}
	if _, err := ChooseTemplate("", nil, nil, []string{"local"}); err == nil || err.Error() == "" {
		t.Errorf("geen template: %v", err)
	}
	if _, err := ChooseTemplate("", nil, apps, nil); err == nil {
		t.Error("download zonder opslag moet falen")
	}
	locals := []string{"local:vztmpl/debian-12-standard_12.7-1_amd64.tar.zst"}
	if got, err := ChooseTemplate(locals[0], locals, nil, nil); err != nil || got.VolID != locals[0] || got.Download {
		t.Errorf("override: %+v %v", got, err)
	}
	if _, err := ChooseTemplate("local:vztmpl/x.tar.zst", locals, nil, nil); err == nil {
		t.Error("onbekende override moet falen")
	}
}

func TestNodePlanNamesIDsAndIPs(t *testing.T) {
	plan, err := NodePlan("CRM-db", 3, 9000, nil)
	if err != nil || len(plan) != 3 {
		t.Fatalf("%+v %v", plan, err)
	}
	for i, p := range plan {
		if p.Seq != i+1 || p.Hostname != "crm-db-"+string(rune('1'+i)) || p.VMID != 9000+i || p.IP != "dhcp" {
			t.Errorf("%d: %+v", i, p)
		}
	}
	plan, err = NodePlan("x", 2, 100, []string{" 10.0.0.5/24", "10.0.0.6/24"})
	if err != nil || plan[0].IP != "10.0.0.5/24" || plan[1].IP != "10.0.0.6/24" {
		t.Fatalf("%+v %v", plan, err)
	}
	if _, err := NodePlan("x", 3, 100, []string{"10.0.0.5/24"}); err == nil {
		t.Error("aantal ips klopt niet")
	}
	if _, err := NodePlan("x", 0, 100, nil); err == nil {
		t.Error("nul nodes")
	}
}

func TestFailureMessageIsOneLineWithoutSecrets(t *testing.T) {
	step := "Gezondheid controleren"
	cases := []struct {
		err     error
		secrets []string
		want    string
	}{
		{errors.New("timeout"), nil, step + ": timeout"},
		{errors.New("boem\ngoroutine 1 [running]:\nmain.go:10"), nil, step + ": boem"},
		{errors.New("\n  eerste regel \nrest"), nil, step + ": eerste regel"},
		{errors.New("401 voor token S3CR3T bij host"), []string{"S3CR3T"}, step + ": 401 voor token *** bij host"},
		{errors.New("zonder geheim"), []string{""}, step + ": zonder geheim"},
		{nil, nil, step + ": onbekende fout"},
	}
	for _, c := range cases {
		if got := FailureMessage(step, c.err, c.secrets); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
	long := FailureMessage(step, errors.New(strings.Repeat("é", 1000)), nil)
	if n := len([]rune(long)); n > MaxMessage || !strings.HasSuffix(long, "…") {
		t.Errorf("lengte %d: %q", n, long)
	}
}

func TestStartArgs(t *testing.T) {
	got, err := StartArgs("10.0.0.11/24", "", 1)
	want := []string{"start", "--advertise_address=10.0.0.11", "--base_dir=/var/lib/yugabyte", "--master_flags=replication_factor=1"}
	if err != nil || strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("%v %v", got, err)
	}
	got, err = StartArgs("10.0.0.12", "10.0.0.11/24", 3)
	if err != nil || got[len(got)-1] != "--join=10.0.0.11" {
		t.Fatalf("%v %v", got, err)
	}
	for _, c := range []struct {
		ip, join string
		rf       int
	}{{"geen-ip", "", 1}, {"10.0.0.1", "x;y", 3}, {"10.0.0.1", "", 2}} {
		if _, err := StartArgs(c.ip, c.join, c.rf); err == nil {
			t.Errorf("%+v moet falen", c)
		}
	}
}
