package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

func main() {
	sushiDB, err := sql.Open("postgres", "host=localhost port=5432 user=postgres password=Clb119520919! dbname=sushi sslmode=disable")
	if err != nil {
		log.Fatal("Cannot connect:", err)
	}
	defer sushiDB.Close()

	// 检查products表结构
	rows, _ := sushiDB.Query(`
		SELECT column_name, data_type, is_nullable 
		FROM information_schema.columns 
		WHERE table_name = 'products' ORDER BY ordinal_position
	`)
	fmt.Println("products 表结构:")
	for rows.Next() {
		var colName, dataType string
		var nullable string
		rows.Scan(&colName, &dataType, &nullable)
		fmt.Printf("  %s: %s (nullable: %s)\n", colName, dataType, nullable)
	}
	rows.Close()

	// 查看现有商品
	prodRows, _ := sushiDB.Query("SELECT id, name, original_price FROM products LIMIT 5")
	fmt.Println("\n现有商品:")
	for prodRows.Next() {
		var id int
		var name string
		var price float64
		prodRows.Scan(&id, &name, &price)
		fmt.Printf("  %d: %s - €%.2f\n", id, name, price)
	}
}
