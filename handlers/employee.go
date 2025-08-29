package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"example.com/employee-api/db"
	"example.com/employee-api/models"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func setJSONHeader(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
}

// POST /employees
func CreateEmployee(w http.ResponseWriter, r *http.Request) {
	setJSONHeader(w)
	var emp models.Employee
	if err := json.NewDecoder(r.Body).Decode(&emp); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if emp.FullName == "" || emp.Email == "" || emp.Position == "" || emp.Salary <= 0 || emp.DateOfJoining == "" {
		http.Error(w, "Missing or invalid fields", http.StatusBadRequest)
		return
	}

	var exists string
	err := db.DB.QueryRow("SELECT id FROM employees WHERE email=?", emp.Email).Scan(&exists)
	if err != sql.ErrNoRows {
		http.Error(w, "Email already exists", http.StatusBadRequest)
		return
	}

	emp.ID = uuid.New().String()
	query := `INSERT INTO employees (id, full_name, email, position, salary, date_of_joining) VALUES (?, ?, ?, ?, ?, ?)`
	_, err = db.DB.Exec(query, emp.ID, emp.FullName, emp.Email, emp.Position, emp.Salary, emp.DateOfJoining)
	if err != nil {
		log.Println("DB Insert Error:", err)
		http.Error(w, "Failed to create employee: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf(" POST /employees - Employee created: %s (%s) from %s", emp.FullName, emp.ID, r.RemoteAddr)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(emp)
}

// GET /employees
func GetEmployees(w http.ResponseWriter, r *http.Request) {
	setJSONHeader(w)
	rows, err := db.DB.Query("SELECT id, full_name, email, position, salary, date_of_joining FROM employees")
	if err != nil {
		log.Println("DB Query Error:", err)
		http.Error(w, "Failed to fetch employees", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var emp models.Employee
		if err := rows.Scan(&emp.ID, &emp.FullName, &emp.Email, &emp.Position, &emp.Salary, &emp.DateOfJoining); err != nil {
			log.Println("Row Scan Error:", err)
			http.Error(w, "Failed to scan employee", http.StatusInternalServerError)
			return
		}
		employees = append(employees, emp)
	}

	if employees == nil {
		employees = []models.Employee{}
	}

	json.NewEncoder(w).Encode(employees)
}

// GET /employees/{id}
func GetEmployeeByID(w http.ResponseWriter, r *http.Request) {
	setJSONHeader(w)
	id := mux.Vars(r)["id"]
	var emp models.Employee

	query := "SELECT id, full_name, email, position, salary, date_of_joining FROM employees WHERE id = ?"
	err := db.DB.QueryRow(query, id).Scan(&emp.ID, &emp.FullName, &emp.Email, &emp.Position, &emp.Salary, &emp.DateOfJoining)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Employee not found", http.StatusNotFound)
		} else {
			log.Println("DB QueryRow Error:", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
		}
		return
	}

	json.NewEncoder(w).Encode(emp)
}

// PUT /employees/{id}
func UpdateEmployee(w http.ResponseWriter, r *http.Request) {
	setJSONHeader(w)
	id := mux.Vars(r)["id"]
	var emp models.Employee

	if err := json.NewDecoder(r.Body).Decode(&emp); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if emp.FullName == "" || emp.Email == "" || emp.Position == "" || emp.Salary <= 0 || emp.DateOfJoining == "" {
		http.Error(w, "Missing or invalid fields", http.StatusBadRequest)
		return
	}

	var exists string
	err := db.DB.QueryRow("SELECT id FROM employees WHERE id=?", id).Scan(&exists)
	if err == sql.ErrNoRows {
		http.Error(w, "Employee not found", http.StatusNotFound)
		return
	}

	err = db.DB.QueryRow("SELECT id FROM employees WHERE email=? AND id!=?", emp.Email, id).Scan(&exists)
	if err != sql.ErrNoRows {
		http.Error(w, "Email already exists", http.StatusBadRequest)
		return
	}

	query := `UPDATE employees SET full_name=?, email=?, position=?, salary=?, date_of_joining=? WHERE id=?`
	res, err := db.DB.Exec(query, emp.FullName, emp.Email, emp.Position, emp.Salary, emp.DateOfJoining, id)
	if err != nil {
		log.Println("DB Update Error:", err)
		http.Error(w, "Failed to update employee", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Employee not found", http.StatusNotFound)
		return
	}

	log.Printf(" PUT /employees - Employee updated: %s (%s)", emp.FullName, id)
	emp.ID = id
	json.NewEncoder(w).Encode(emp)
}

// DELETE /employees/{id}
func DeleteEmployee(w http.ResponseWriter, r *http.Request) {
	setJSONHeader(w)
	id := mux.Vars(r)["id"]

	// Get employee name for logging
	var fullName string
	_ = db.DB.QueryRow("SELECT full_name FROM employees WHERE id=?", id).Scan(&fullName)

	res, err := db.DB.Exec("DELETE FROM employees WHERE id = ?", id)
	if err != nil {
		log.Println("DB Delete Error:", err)
		http.Error(w, "Failed to delete employee", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Employee not found", http.StatusNotFound)
		return
	}

	log.Printf(" DELETE /employees - Employee deleted: %s (%s)", fullName, id)
	w.WriteHeader(http.StatusNoContent)
}
