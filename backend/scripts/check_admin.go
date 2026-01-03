package main

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
)

func main() {
	db, err := sql.Open("postgres", "host=localhost port=5432 user=postgres password=Clb119520919! dbname=sushi sslmode=disable")
	if err != nil {
		fmt.Println("DB connection error:", err)
		return
	}
	defer db.Close()

	rows, err := db.Query("SELECT id, email, role FROM admins")
	if err != nil {
		fmt.Println("Query error:", err)
		return
	}
	defer rows.Close()

	fmt.Println("=== Admins ===")
	count := 0
	for rows.Next() {
		var id int
		var email, role string
		rows.Scan(&id, &email, &role)
		fmt.Printf("ID=%d: %s (%s)\n", id, email, role)
		count++
	}
	if count == 0 {
		fmt.Println("No admin users found")
	}
}
