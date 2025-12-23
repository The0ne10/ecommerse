package user

import "time"

type User struct {
	ID        string    `json:"id" db:"id"`
	Email     string    `json:"email" db:"email"`
	Password  string    `json:"-" db:"password"`
	Role      Role      `json:"role" db:"role"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

func NewUser(email string, hashedPassword string, role Role) (*User, error) {
	if !role.IsValid() {
		return nil, ErrInvalidRole
	}

	return &User{
		Email:    email,
		Password: hashedPassword,
		Role:     role,
	}, nil
}

func (u *User) ChangeRole(newRole Role) error {
	if !newRole.IsValid() {
		return ErrInvalidRole
	}
	u.Role = newRole
	return nil
}
