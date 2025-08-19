package main

import (
    "log"
    "net/http"
    "backend/utils"
    "backend/models"
    "backend/routes"
)

func main() {
    utils.InitDB()
    // Auto-migrate models
    utils.DB.AutoMigrate(&models.Construction{}, &models.User{}, &models.Complaint{}, &models.Alert{}, &models.Property{})

    router := routes.RegisterRoutes()
    log.Println("Starting server on :8080")
    log.Fatal(http.ListenAndServe(":8080", router))
}