package model

// Role identifies an AddYatra actor. Expand carefully — API auth depends on these values.
type Role string

const (
	RoleCustomer Role = "CUSTOMER"
	RoleDriver   Role = "DRIVER"
	RoleOwner    Role = "OWNER"
)

// Valid reports whether the role is known.
func (r Role) Valid() bool {
	switch r {
	case RoleCustomer, RoleDriver, RoleOwner:
		return true
	default:
		return false
	}
}
