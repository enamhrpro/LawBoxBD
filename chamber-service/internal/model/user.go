package model

import "time"

type Role string

const (
	RoleMasterAdmin  Role = "masteradmin"
	RoleAdmin        Role = "admin"
	RoleAdvocate     Role = "advocate"
	RoleClerk        Role = "clerk"
	RoleClient       Role = "client"
	RoleAccountant   Role = "accountant"
)

type User struct {
	ID        string    `db:"id"         json:"id"`
	ChamberID string    `db:"chamber_id" json:"chamber_id"`
	Name      string    `db:"name"       json:"name"`
	Email     string    `db:"email"      json:"email"`
	Password  string    `db:"password"   json:"-"`
	Role      Role      `db:"role"       json:"role"`
	IsActive  bool      `db:"is_active"  json:"is_active"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

type CreateUserRequest struct {
	Name     string `json:"name"     binding:"required,min=2,max=100"`
	Email    string `json:"email"    binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Role     Role   `json:"role"     binding:"required,oneof=admin advocate clerk client accountant"`
}

type UpdateUserRequest struct {
	Name     string `json:"name"      binding:"omitempty,min=2,max=100"`
	Role     Role   `json:"role"      binding:"omitempty,oneof=admin advocate clerk client accountant"`
	IsActive *bool  `json:"is_active"`
}
