package domain

import "time"

type User struct {
	ID       string
	Email    string
	Password string
	TenantID string
	Role     Role
}

type Project struct {
	ID        string
	Name      string
	TenantID  string
	CreatedAt time.Time
}
