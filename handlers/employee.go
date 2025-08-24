package handlers

import (
	"encoding/json"
	"net/http"

	"example.com/employee-api/db"
	"example.com/employee-api/models"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// POST /employees
func CreateEmployee(w http.ResponseWriter, r *http.Request) {
	var emp models.Employee
	if err := json.NewDecoder(r.Body).Decode(&emp); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	if emp.FullName == "" || emp.Email == "" || emp.Position == "" || emp.Salary <= 0 || emp.DateOfJoining == "" {
		http.Error(w, "Missing or invalid fields", http.StatusBadRequest)
		return
	}
	emp.ID = uuid.New().String()
	query := `INSERT INTO employees (id, full_name, email, position, salary, date_of_joining) VALUES (?, ?, ?, ?, ?, ?)`
	_, err := db.DB.Exec(query, emp.ID, emp.FullName, emp.Email, emp.Position, emp.Salary, emp.DateOfJoining)
	if err != nil {
		http.Error(w, "Failed to create employee: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(emp)
}

// GET /employees
func GetEmployees(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query("SELECT id, full_name, email, position, salary, date_of_joining FROM employees")
	if err != nil {
		http.Error(w, "Failed to fetch employees: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var employees []models.Employee
	for rows.Next() {
		var emp models.Employee
		if err := rows.Scan(&emp.ID, &emp.FullName, &emp.Email, &emp.Position, &emp.Salary, &emp.DateOfJoining); err != nil {
			http.Error(w, "Failed to scan employee: "+err.Error(), http.StatusInternalServerError)
			return
		}
		employees = append(employees, emp)
	}
	json.NewEncoder(w).Encode(employees)
}

// GET /employees/{id}
func GetEmployeeByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var emp models.Employee
	query := "SELECT id, full_name, email, position, salary, date_of_joining FROM employees WHERE id = ?"
	err := db.DB.QueryRow(query, id).Scan(&emp.ID, &emp.FullName, &emp.Email, &emp.Position, &emp.Salary, &emp.DateOfJoining)
	if err != nil {
		http.Error(w, "Employee not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(emp)
}

// PUT /employees/{id}
func UpdateEmployee(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var emp models.Employee
	if err := json.NewDecoder(r.Body).Decode(&emp); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	query := `UPDATE employees SET full_name=?, email=?, position=?, salary=?, date_of_joining=? WHERE id=?`
	_, err := db.DB.Exec(query, emp.FullName, emp.Email, emp.Position, emp.Salary, emp.DateOfJoining, id)
	if err != nil {
		http.Error(w, "Failed to update employee: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(emp)
}

// DELETE /employees/{id}
func DeleteEmployee(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := db.DB.Exec("DELETE FROM employees WHERE id = ?", id)
	if err != nil {
		http.Error(w, "Failed to delete employee: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
