package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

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
func main() {

	connectDB()

	http.HandleFunc("/students", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			getStudents(w, r)
		} else if r.Method == http.MethodPost {
			addStudent(w, r)
		} else {
			http.Error(w, "Method not allowed", 405)
		}
	})
	
	fmt.Println("Server running on http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
