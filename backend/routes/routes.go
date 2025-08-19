
package routes

import (
    "github.com/gorilla/mux"
    "backend/controllers"
)

func RegisterRoutes() *mux.Router {
    router := mux.NewRouter()

    // Construction routes
    router.HandleFunc("/constructions", controllers.GetConstructions).Methods("GET")
    router.HandleFunc("/constructions/{id}", controllers.GetConstruction).Methods("GET")
    router.HandleFunc("/constructions", controllers.CreateConstruction).Methods("POST")
    router.HandleFunc("/constructions/{id}", controllers.UpdateConstruction).Methods("PUT")
    router.HandleFunc("/constructions/{id}", controllers.DeleteConstruction).Methods("DELETE")

    // User routes
    router.HandleFunc("/users", controllers.GetUsers).Methods("GET")
    router.HandleFunc("/users", controllers.CreateUser).Methods("POST")

    // Complaint routes
    router.HandleFunc("/complaints", controllers.GetComplaints).Methods("GET")
    router.HandleFunc("/complaints", controllers.CreateComplaint).Methods("POST")

    // Alert routes
    router.HandleFunc("/alerts", controllers.GetAlerts).Methods("GET")
    router.HandleFunc("/alerts", controllers.CreateAlert).Methods("POST")

    // Property routes
    router.HandleFunc("/properties", controllers.GetProperties).Methods("GET")
    router.HandleFunc("/properties", controllers.CreateProperty).Methods("POST")

    return router
}