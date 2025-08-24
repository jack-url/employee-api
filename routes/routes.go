package routes

import (
	"example.com/employee-api/handlers"
	"github.com/gorilla/mux"
)

func RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/employees", handlers.CreateEmployee).Methods("POST")
	// You can add more routes here, for example:
	// r.HandleFunc("/employees", handlers.GetEmployees).Methods("GET")
	// r.HandleFunc("/employees/{id}", handlers.GetEmployeeByID).Methods("GET")
	// r.HandleFunc("/employees/{id}", handlers.UpdateEmployee).Methods("PUT")
	// r.HandleFunc("/employees/{id}", handlers.DeleteEmployee).Methods("DELETE")
}
