package routes

import (
	"example.com/employee-api/handlers"
	"github.com/gorilla/mux"
)

func RegisterRoutes(r *mux.Router) {
	// /employees route handles GET and POST
	r.HandleFunc("/employees", handlers.GetEmployees).Methods("GET")
	r.HandleFunc("/employees", handlers.CreateEmployee).Methods("POST")

	// /employees/{id} route handles GET, PUT, DELETE
	r.HandleFunc("/employees/{id}", handlers.GetEmployeeByID).Methods("GET")
	r.HandleFunc("/employees/{id}", handlers.UpdateEmployee).Methods("PUT")
	r.HandleFunc("/employees/{id}", handlers.DeleteEmployee).Methods("DELETE")
}
