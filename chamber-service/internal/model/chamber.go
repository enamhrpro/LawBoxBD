package model

import "time"

type Plan string
type ChamberStatus string

const (
	PlanStarter    Plan = "starter"
	PlanPro        Plan = "pro"
	PlanEnterprise Plan = "enterprise"

	StatusActive    ChamberStatus = "active"
	StatusSuspended ChamberStatus = "suspended"
	StatusExpired   ChamberStatus = "expired"
)

type Chamber struct {
	ID         string        `db:"id"          json:"id"`
	Name       string        `db:"name"        json:"name"`
	Slug       string        `db:"slug"        json:"slug"`
	Plan       Plan          `db:"plan"        json:"plan"`
	Status     ChamberStatus `db:"status"      json:"status"`
	AdminEmail string        `db:"admin_email" json:"admin_email"`
	Phone      string        `db:"phone"       json:"phone"`
	Address    string        `db:"address"     json:"address"`
	PaidUntil  *time.Time    `db:"paid_until"  json:"paid_until"`
	CreatedAt  time.Time     `db:"created_at"  json:"created_at"`
	UpdatedAt  time.Time     `db:"updated_at"  json:"updated_at"`
}

type CreateChamberRequest struct {
	Name       string `json:"name"        binding:"required,min=2,max=100"`
	Slug       string `json:"slug"        binding:"required,min=2,max=50"`
	Plan       Plan   `json:"plan"        binding:"required,oneof=starter pro enterprise"`
	AdminEmail string `json:"admin_email" binding:"required,email"`
	Phone      string `json:"phone"`
	Address    string `json:"address"`
}

// SetupChamberRequest is used by new admins registering their own firm via the public sign-up flow.
type SetupChamberRequest struct {
	FirmName  string `json:"firm_name"  binding:"required,min=2,max=100"`
	AdminName string `json:"admin_name" binding:"required"`
	Email     string `json:"email"      binding:"required,email"`
	Phone     string `json:"phone"`
}

type UpdateChamberRequest struct {
	Name    string        `json:"name"    binding:"omitempty,min=2,max=100"`
	Plan    Plan          `json:"plan"    binding:"omitempty,oneof=starter pro enterprise"`
	Status  ChamberStatus `json:"status"  binding:"omitempty,oneof=active suspended expired"`
	Phone   string        `json:"phone"`
	Address string        `json:"address"`
}
