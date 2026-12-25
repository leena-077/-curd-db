package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	_ "github.com/lib/pq"
)

var db *sql.DB

type Student struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Age        int    `json:"age"`
	Department string `json:"department"`
}

func connectDB() {
	var err error

	connStr := "host=localhost port=5432 user=postgres password=savi1234 dbname=notes sslmode=disable"

	db, err = sql.Open("postgres", connStr)

	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Database connected!")
}

// GET METHOD
func getStudents(w http.ResponseWriter, r *http.Request) {

	rows, err := db.Query("SELECT id, name, age, department FROM students")

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	defer rows.Close()

	var students []Student

	for rows.Next() {
		var s Student

		err := rows.Scan(&s.ID, &s.Name, &s.Age, &s.Department)

		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		students = append(students, s)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(students)
}

// GET STUDENT BY ID
func getStudentByID(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")

	if len(parts) != 2 || parts[0] != "students" {
		http.Error(w, "Invalid student ID", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(parts[1])
	if err != nil {
		http.Error(w, "Invalid student ID", http.StatusBadRequest)
		return
	}

	var s Student
	err = db.QueryRow(
		"SELECT id, name, age, department FROM students WHERE id = $1",
		id,
	).Scan(&s.ID, &s.Name, &s.Age, &s.Department)

	if err == sql.ErrNoRows {
		http.Error(w, "Student not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s)
}

// POST METHOD
func addStudent(w http.ResponseWriter, r *http.Request) {

	var s Student

	err := json.NewDecoder(r.Body).Decode(&s)

	if err != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}

	err = db.QueryRow(
		"INSERT INTO students (name, age, department) VALUES ($1, $2, $3) RETURNING id",
		s.Name, s.Age, s.Department,
	).Scan(&s.ID)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(s)
}

// PUT METHOD
func updateStudent(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")

	if len(parts) != 2 || parts[0] != "students" {
		http.Error(w, "Invalid student ID", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(parts[1])
	if err != nil {
		http.Error(w, "Invalid student ID", http.StatusBadRequest)
		return
	}

	var s Student
	err = json.NewDecoder(r.Body).Decode(&s)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	err = db.QueryRow(
		`UPDATE students
         SET name = $1, age = $2, department = $3
         WHERE id = $4
         RETURNING id, name, age, department`,
		s.Name, s.Age, s.Department, id,
	).Scan(&s.ID, &s.Name, &s.Age, &s.Department)

	if err == sql.ErrNoRows {
		http.Error(w, "Student not found", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s)
}

// DELETE METHOD
func deleteStudent(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")

	if len(parts) != 2 || parts[0] != "students" {
		http.Error(w, "Invalid student ID", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(parts[1])
	if err != nil {
		http.Error(w, "Invalid student ID", http.StatusBadRequest)
		return
	}

	result, err := db.Exec("DELETE FROM students WHERE id = $1", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if rowsAffected == 0 {
		http.Error(w, "Student not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func main() {

	connectDB()

	studentHandler := func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		isCollection := len(parts) == 1 && parts[0] == "students"
		isStudent := len(parts) == 2 && parts[0] == "students"

		if r.Method == http.MethodGet {
			switch {
			case isCollection:
				getStudents(w, r)
			case isStudent:
				getStudentByID(w, r)
			default:
				http.Error(w, "Invalid student route", http.StatusBadRequest)
			}
		} else if r.Method == http.MethodPost {
			if isCollection {
				addStudent(w, r)
			} else {
				http.Error(w, "Use /students to create a student", http.StatusBadRequest)
			}
		} else if r.Method == http.MethodPut {
			if isStudent {
				updateStudent(w, r)
			} else {
				http.Error(w, "Invalid student ID", http.StatusBadRequest)
			}
		} else if r.Method == http.MethodDelete {
			if isStudent {
				deleteStudent(w, r)
			} else {
				http.Error(w, "Invalid student ID", http.StatusBadRequest)
			}
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}

	http.HandleFunc("/students/", studentHandler)

	log.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))

}
