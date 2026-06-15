package models

import (
	"time"

	"github.com/google/uuid"
)

// Attendance records whether a student was present at a specific ClassSession.
// Attendance is marked per session, allowing the institute to track
// attendance per class, per week, per month, and yearly.
type Attendance struct {
	ID uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`

	Status string `gorm:"type:varchar(50);not null;default:'PRESENT';check:chk_attendance_status,status IN ('PRESENT','ABSENT','LATE')" json:"status"`

	SessionID uuid.UUID `gorm:"type:uuid;not null;index:idx_attendance_session_student,unique" json:"session_id"`
	StudentID uuid.UUID `gorm:"type:uuid;not null;index:idx_attendance_session_student,unique" json:"student_id"`
	MarkedBy  uuid.UUID `gorm:"type:uuid;not null;index" json:"marked_by"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Session      *ClassSession `gorm:"foreignKey:SessionID" json:"session,omitempty"`
	Student      *Student      `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	MarkedByUser *User         `gorm:"foreignKey:MarkedBy" json:"marked_by_user,omitempty"`
}
