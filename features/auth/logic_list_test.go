package auth

import "testing"

func TestValidateRoleFilter(t *testing.T) {
	cases := []struct {
		role  string
		valid bool
	}{
		{"", true}, {"admin", true}, {"user", true}, {"baas", false}, {"ADMIN", false},
	}
	for _, c := range cases {
		got := ValidateRoleFilter(c.role)
		if (got == "") != c.valid {
			t.Errorf("%q: kreeg %q", c.role, got)
		}
	}
}

func TestSliceUsers(t *testing.T) {
	us := []User{{ID: 1}, {ID: 2}, {ID: 3}}
	cases := []struct {
		name          string
		limit, offset int
		wantIDs       []int64
	}{
		{"begin", 2, 0, []int64{1, 2}},
		{"midden", 1, 1, []int64{2}},
		{"limit groter dan rest", 10, 2, []int64{3}},
		{"offset voorbij einde", 5, 3, nil},
		{"offset ver voorbij einde", 5, 99, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := SliceUsers(us, c.limit, c.offset)
			if got == nil || len(got) != len(c.wantIDs) {
				t.Fatalf("kreeg %#v", got)
			}
			for i, id := range c.wantIDs {
				if got[i].ID != id {
					t.Errorf("plek %d: %d", i, got[i].ID)
				}
			}
		})
	}
}

func TestPageUsersMapsViewsAndKeepsCounters(t *testing.T) {
	p := PageUsers([]User{{ID: 7, Username: "a", Email: "a@x.nl", PasswordHash: "geheim", Role: RoleAdmin}}, 12, 1, 4)
	if p.Total != 12 || p.Limit != 1 || p.Offset != 4 || len(p.Items) != 1 {
		t.Fatalf("kreeg %+v", p)
	}
	if p.Items[0].ID != 7 || p.Items[0].Email != "a@x.nl" || p.Items[0].Role != RoleAdmin {
		t.Errorf("item: %+v", p.Items[0])
	}
}

func TestPageUsersEmptyHasNonNilItems(t *testing.T) {
	if p := PageUsers(nil, 0, 50, 0); p.Items == nil || len(p.Items) != 0 {
		t.Errorf("kreeg %#v", p.Items)
	}
}
