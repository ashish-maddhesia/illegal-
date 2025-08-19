package models

import "time"

// Complaint represents a citizen complaint
type Complaint struct {
    ID             uint      `json:"id" gorm:"primaryKey"`
    UserID         uint      `json:"user_id"`
    ConstructionID uint      `json:"construction_id"`
    Description    string    `json:"description"`
    Status         string    `json:"status"` // "open", "in-progress", "closed"
    CreatedAt      time.Time `json:"created_at"`
    UpdatedAt      time.Time `json:"updated_at"`
}