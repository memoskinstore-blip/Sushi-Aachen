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

	fmt.Println("=== Admin Users ===")
	rows, err := db.Query("SELECT id, username, role, LENGTH(password_hash), LENGTH(password) FROM admins")
	if err != nil {
		fmt.Println("Query error:", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id, username, role string
		var hashLen, pwdLen int
		rows.Scan(&id, &username, &role, &hashLen, &pwdLen)
		fmt.Printf("ID=%s: %s (role=%s), password_hash len=%d, password len=%d\n", id, username, role, hashLen, pwdLen)
	}
}
