package main

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	db, err := sql.Open("postgres", "host=localhost port=5432 user=postgres password=Clb119520919! dbname=sushi sslmode=disable")
	if err != nil {
		fmt.Println("DB connection error:", err)
		return
	}
	defer db.Close()

	// 生成新密码哈希
	password := "admin123456"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println("Hash error:", err)
		return
	}

	// 更新密码哈希到正确的列
	result, err := db.Exec("UPDATE admins SET password_hash = $1 WHERE username = 'admin'", string(hashedPassword))
	if err != nil {
		fmt.Println("Update error:", err)
		return
	}

	rows, _ := result.RowsAffected()
	fmt.Printf("Updated %d admin user(s)\n", rows)

	// 验证
	var storedHash string
	err = db.QueryRow("SELECT password_hash FROM admins WHERE username = $1", "admin").Scan(&storedHash)
	if err != nil {
		fmt.Println("Query error:", err)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password))
	if err == nil {
		fmt.Println("✅ Password verified successfully!")
	} else {
		fmt.Println("❌ Password verification failed")
	}
}
