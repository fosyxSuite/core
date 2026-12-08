package storage

import "testing"

func TestExceedsQuota(t *testing.T) {
	cases := []struct {
		used, add, quota int64
		want             bool
	}{
		{0, 10, 10, false},
		{6, 5, 10, true},
		{6, 4, 10, false},
		{10, 1, 10, true},
		{0, 0, 0, false},
	}
	for _, c := range cases {
		if got := ExceedsQuota(c.used, c.add, c.quota); got != c.want {
			t.Errorf("ExceedsQuota(%d,%d,%d) = %v", c.used, c.add, c.quota, got)
		}
	}
}

func TestParseQuota(t *testing.T) {
	cases := []struct {
		in      string
		want    int64
		wantErr bool
	}{
		{"", DefaultQuota, false},
		{"  ", DefaultQuota, false},
		{"2048", 2048, false},
		{" 5 ", 5, false},
		{"abc", 0, true},
		{"0", 0, true},
		{"-5", 0, true},
		{"1.5", 0, true},
	}
	for _, c := range cases {
		got, err := ParseQuota(c.in)
		if (err != nil) != c.wantErr || (!c.wantErr && got != c.want) {
			t.Errorf("ParseQuota(%q) = %d, %v", c.in, got, err)
		}
	}
	if DefaultQuota != 1073741824 {
		t.Fatalf("standaard = %d", DefaultQuota)
	}
}
