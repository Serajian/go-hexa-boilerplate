package user

// Role is what a user is allowed to do.
type Role string

const (
	AdminRole Role = "ADMIN"
	UserRole  Role = "USER"
)
