package types

// Allowed system roles
const (
	RoleEmployee = "employee"
	RoleAdmin    = "admin"
	RoleGuard    = "guard"
)

var ValidRoles = []string{RoleEmployee, RoleAdmin, RoleGuard}

func IsValidRole(role string) bool {
	for _, r := range ValidRoles {
		if role == r {
			return true
		}
	}
	return false
}