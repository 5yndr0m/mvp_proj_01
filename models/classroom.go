package models

import (
	"time"

	"github.com/google/uuid"
)

// Classroom represents a physical room in the institute.
//
// IsUsable reflects whether the room is fit for use (e.g. not under maintenance).
// Occupancy (free vs occupied at a given time) is derived from ClassSession data
// and does not need a static field here. Use ClassSession queries to detect conflicts.
type Classroom struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	Name     string `gorm:"type:varchar(255);not null;unique" json:"name"`
	Capacity int    `gorm:"type:integer;not null" json:"capacity"`
	IsUsable bool   `gorm:"type:boolean;not null" json:"is_usable"`

	CreatedBy uuid.UUID `gorm:"type:uuid;not null" json:"created_by"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	CreatedByUser *User `gorm:"foreignKey:CreatedBy" json:"created_by_user,omitempty"`
}
