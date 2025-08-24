package db

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func InitDB() {
	var err error
	// MySQL connection string with your credentials
	dsn := "root:Born2001$@tcp(127.0.0.1:3306)/employee_db?parseTime=true"
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Failed to connect to DB:", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("DB ping failed:", err)
	}

	log.Println("Database connected successfully.")

	// Create table if not exists
	query := `CREATE TABLE IF NOT EXISTS employees (
		id VARCHAR(36) PRIMARY KEY,
		full_name VARCHAR(255) NOT NULL,
		email VARCHAR(255) NOT NULL UNIQUE,
		position VARCHAR(255) NOT NULL,
		salary DECIMAL(10,2) NOT NULL CHECK (salary > 0),
		date_of_joining DATE NOT NULL
	)`
	if _, err := DB.Exec(query); err != nil {
		log.Fatal("Failed to create employees table:", err)
	}
}
