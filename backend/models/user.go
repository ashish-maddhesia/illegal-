package models


import "time"

// User represents a system user (official or citizen)
type User struct {
    ID        uint      `json:"id" gorm:"primaryKey"`
    Name      string    `json:"name"`
    Email     string    `json:"email" gorm:"unique"`
    Role      string    `json:"role"` // "citizen", "officer", "admin"
    Password  string    `json:"password"` // hashed
    CreatedAt time.Time `json:"created_at"`
}