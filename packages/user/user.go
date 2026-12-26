package user

import "time"

// User mirrors the nullable fields in the CRM identity schema.
type User struct {
	ID             uint32 `gorm:"primaryKey"`
	Name           string
	Email          string
	Password       *string `json:"-"`
	Status         bool
	ViewPermission *string
	RoleID         uint32
	RememberToken  *string `json:"-"`
	CreatedAt      *time.Time
	UpdatedAt      *time.Time
	Image          *string
}
