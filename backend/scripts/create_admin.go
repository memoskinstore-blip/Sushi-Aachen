package main

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
	"time"
)

func main() {
	db, err := sql.Open("postgres", "host=localhost port=5432 user=postgres password=Clb119520919! dbname=sushi sslmode=disable")
	if err != nil {
		fmt.Println("DB connection error:", err)
		return
	}
	defer db.Close()

	// 密码加密
	password := "admin123456"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println("Password hash error:", err)
		return
	}

	// 检查是否已存在
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM admins WHERE username = $1", "admin").Scan(&count)
	if err != nil {
		fmt.Println("Query error:", err)
		return
	}

	if count > 0 {
		fmt.Println("Admin user 'admin' already exists")
		// 更新密码
		_, err = db.Exec("UPDATE admins SET password = $1 WHERE username = 'admin'", string(hashedPassword))
		if err != nil {
			fmt.Println("Update error:", err)
		} else {
			fmt.Println("Password updated successfully")
		}
	} else {
		// 创建管理员
		_, err = db.Exec(`
			INSERT INTO admins (id, username, password, role, created_at)
			VALUES ($1, $2, $3, $4, $5)
		`,
			"admin-"+time.Now().Format("20060102150405"),
			"admin",
			string(hashedPassword),
			"super_admin",
			time.Now(),
		)
		if err != nil {
			fmt.Println("Insert error:", err)
		} else {
			fmt.Println("Admin user created successfully!")
		}
	}

	// 列出所有管理员
	fmt.Println("\n=== Admin Users ===")
	rows, err := db.Query("SELECT id, username, role FROM admins")
	if err != nil {
		fmt.Println("Query error:", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id, username, role string
		rows.Scan(&id, &username, &role)
		fmt.Printf("ID=%s: %s (%s)\n", id, username, role)
	}
}