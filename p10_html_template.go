package main

import (
	"html/template"
	"net/http"
)

// Structure
type Studentdata struct {
	Name  string
	Marks int
}

func main() {

	// Sample data (processed info)
	students := []Studentdata{
		{"Shivam", 85},
		{"Rahul", 90},
		{"Amit", 78},
	}

	// Route handler
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		// Parse HTML template
		tmpl, _ := template.ParseFiles("index.html")

		// Send data to template
		tmpl.Execute(w, students)
	})

	// Start server
	http.ListenAndServe(":8080", nil)
}
