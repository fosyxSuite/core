package auth

// ValidateRoleFilter controleert het optionele role-filter van GET /api/v1/users.
// Leeg -> "" (geen filter, geen fout). IsValidRole(role) waar -> "". Anders -> "must be admin or user".
func ValidateRoleFilter(role string) string {
	// Empty string means no filter, which is always valid.
	if role == "" {
		return ""
	}
	// Only the two defined roles are allowed.
	if role == RoleAdmin || role == RoleUser {
		return ""
	}
	// Any other value is invalid.
	return "must be admin or user"
}

// SliceUsers geeft het deel van users vanaf offset met hooguit limit elementen (volgorde ongewijzigd).
// offset >= len(users) -> lege (niet-nil) slice; limit/offset worden nooit buiten de grenzen gelezen.
func SliceUsers(users []User, limit, offset int) []User {
	// If offset is beyond the slice length, return an empty slice.
	if offset >= len(users) {
		return []User{}
	}
	// Determine the end index, ensuring we don't exceed the slice length.
	end := offset + limit
	if end > len(users) {
		end = len(users)
	}
	return users[offset:end]
}

// PageUsers bouwt de UserPage: Items = elke User via ToUserView (lege, niet-nil slice bij geen gebruikers),
// Total, Limit en Offset worden overgenomen uit de parameters.
func PageUsers(users []User, total, limit, offset int) UserPage {
	// Ensure a non-nil slice for Items even when users is nil or empty.
	var items []UserView
	if len(users) > 0 {
		items = make([]UserView, 0, len(users))
		for _, u := range users {
			items = append(items, ToUserView(u))
		}
	} else {
		items = []UserView{}
	}
	return UserPage{
		Items:  items,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}
}
