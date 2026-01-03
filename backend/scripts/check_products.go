package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

func main() {
	connStr := "host=localhost port=5432 user=postgres password=Clb119520919! dbname=sushi sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 统计所有商品的is_active状态
	fmt.Println("=== 商品状态统计 ===")
	
	var total, active, inactive int
	err = db.QueryRow("SELECT COUNT(*) FROM products").Scan(&total)
	if err != nil {
		log.Fatal(err)
	}
	
	err = db.QueryRow("SELECT COUNT(*) FROM products WHERE is_active = TRUE").Scan(&active)
	if err != nil {
		log.Fatal(err)
	}
	
	err = db.QueryRow("SELECT COUNT(*) FROM products WHERE is_active = FALSE OR is_active IS NULL").Scan(&inactive)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("总商品数: %d\n", total)
	fmt.Printf("活跃商品(is_active=TRUE): %d\n", active)
	fmt.Printf("非活跃商品: %d\n", inactive)
	
	// 列出前10个非活跃商品
	fmt.Println("\n=== 非活跃商品示例 ===")
	rows, err := db.Query("SELECT id, name FROM products WHERE is_active = FALSE OR is_active IS NULL LIMIT 10")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var name []byte
		if err := rows.Scan(&id, &name); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("ID: %d, Name: %s\n", id, string(name))
	}
}