package main

import (
    "fmt"
    "log"
    "net/http"

    "github.com/gorilla/mux"
    "backend/utils"
)

func main() {
    // Connect to PostgreSQL
    utils.ConnectDB()

    // Initialize router
    r := mux.NewRouter()

    // Simple health check route
    r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "✅ API is running and connected to PostgreSQL!")
    }).Methods("GET")

    // Start server
    fmt.Println("🚀 Server running on http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", r))
}