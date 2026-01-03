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

	// 先查看表结构
	fmt.Println("=== Admins Table Structure ===")
	rows, err := db.Query("SELECT column_name, data_type FROM information_schema.columns WHERE table_name = 'admins'")
	if err != nil {
		fmt.Println("Schema query error:", err)
		return
	}
	defer rows.Close()

	columns := []string{}
	for rows.Next() {
		var name, dtype string
		rows.Scan(&name, &dtype)
		fmt.Printf("  %s: %s\n", name, dtype)
		columns = append(columns, name)
	}

	// 检查是否需要添加password列
	hasPassword := false
	for _, col := range columns {
		if col == "password" {
			hasPassword = true
			break
		}
	}

	if !hasPassword {
		fmt.Println("\nAdding password column...")
		_, err = db.Exec("ALTER TABLE admins ADD COLUMN password TEXT")
		if err != nil {
			fmt.Println("Add column error:", err)
			return
		}
		fmt.Println("Password column added!")
	}

	// 加密密码
	password := "admin123456"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println("Password hash error:", err)
		return
	}

	// 更新或创建管理员
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM admins WHERE username = $1", "admin").Scan(&count)
	if err != nil {
		fmt.Println("Query error:", err)
		return
	}

	if count > 0 {
		_, err = db.Exec("UPDATE admins SET password = $1 WHERE username = 'admin'", string(hashedPassword))
		if err != nil {
			fmt.Println("Update error:", err)
		} else {
			fmt.Println("Admin password updated!")
		}
	} else {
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
			fmt.Println("Admin user created!")
		}
	}

	// 验证登录
	fmt.Println("\n=== Testing Login ===")
	var storedPassword string
	err = db.QueryRow("SELECT password FROM admins WHERE username = $1", "admin").Scan(&storedPassword)
	if err != nil {
		fmt.Println("Login test error:", err)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(storedPassword), []byte(password))
	if err == nil {
		fmt.Println("✅ Login test PASSED - password matches!")
	} else {
		fmt.Println("❌ Login test FAILED - password mismatch")
	}
}
