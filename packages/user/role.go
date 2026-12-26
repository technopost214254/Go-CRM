package user

import (
	"encoding/json"
	"time"
)

type Role struct {
	ID             uint32 `gorm:"primaryKey"`
	Name           string
	Description    *string
	PermissionType string
	Permissions    json.RawMessage
	CreatedAt      *time.Time
	UpdatedAt      *time.Time
}
