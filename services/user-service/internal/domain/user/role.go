package user

type Role string

const (
	RoleBuyer   Role = "buyer"
	RoleAdmin   Role = "admin"
	RoleSeller  Role = "seller"
	RoleSupport Role = "support"
)

func (r Role) IsValid() bool {
	switch r {
	case RoleBuyer, RoleAdmin, RoleSeller, RoleSupport:
		return true
	}
	return false
}

func (r Role) String() string {
	return string(r)
}
