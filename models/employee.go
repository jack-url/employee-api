package models

type Employee struct {
	ID            string  `json:"id"`
	FullName      string  `json:"fullName"`
	Email         string  `json:"email"`
	Position      string  `json:"position"`
	Salary        float64 `json:"salary"`
	DateOfJoining string  `json:"dateOfJoining"`
}
