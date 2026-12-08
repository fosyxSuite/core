package dbinstall

import "testing"

func envOf(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestShouldForceFail(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		seq  int
		step string
		want bool
	}{
		{"testmodus 1 en nummer", map[string]string{"TEST_MODE": "1", "DBINSTALL_FAIL_STEP": "3"}, 3, StepInstall, true},
		{"testmodus true op naam", map[string]string{"TEST_MODE": "TRUE", "DBINSTALL_FAIL_STEP": "installeren"}, 9, "Installeren", true},
		{"APP_ENV test", map[string]string{"APP_ENV": "test", "DBINSTALL_FAIL_STEP": "2"}, 2, StepSystem, true},
		{"andere stap", map[string]string{"TEST_MODE": "1", "DBINSTALL_FAIL_STEP": "3"}, 2, StepSystem, false},
		{"niet in testmodus", map[string]string{"DBINSTALL_FAIL_STEP": "3"}, 3, StepInstall, false},
		{"APP_ENV prod", map[string]string{"APP_ENV": "prod", "DBINSTALL_FAIL_STEP": "3"}, 3, StepInstall, false},
		{"leeg", map[string]string{"TEST_MODE": "1"}, 3, StepInstall, false},
	}
	for _, c := range cases {
		if got := ShouldForceFail(envOf(c.env), c.seq, c.step); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestForcedFailureFailsOncePerOperationStep(t *testing.T) {
	p := Params{Job: InstallJob{OperationID: "op-forced-1"}}
	p.Getenv = envOf(map[string]string{"TEST_MODE": "1", "DBINSTALL_FAIL_STEP": "3"})
	if err := forcedFailure(p, 2, StepSystem); err != nil {
		t.Fatalf("stap 2 mag niet falen: %v", err)
	}
	if err := forcedFailure(p, 3, StepInstall); err == nil {
		t.Fatal("stap 3 moet falen in testmodus")
	}
	if err := forcedFailure(p, 3, StepInstall); err != nil {
		t.Fatalf("na opnieuw proberen mag stap 3 slagen: %v", err)
	}
}

func TestForcedFailureIgnoredOutsideTestMode(t *testing.T) {
	p := Params{Job: InstallJob{OperationID: "op-forced-2"}}
	p.Getenv = envOf(map[string]string{"DBINSTALL_FAIL_STEP": "3"})
	if err := forcedFailure(p, 3, StepInstall); err != nil {
		t.Fatalf("buiten testmodus geen fout: %v", err)
	}
}
