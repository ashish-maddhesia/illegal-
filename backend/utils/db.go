package utils

import (
    "fmt"
    "log"

    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
    // Render PostgreSQL connection string
    dsn := "postgres://ashish121_user:e2eQ82Oz3YyKHLQgO3J8bYUSwg7PeljD@dpg-d2ibhg6r433s738hdqmg-a.oregon-postgres.render.com:5432/ashish121?sslmode=require"

    var err error
    DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatalf("Failed to connect to database: %v", err)
    }

    fmt.Println("✅ Connected to PostgreSQL on Render")
}
