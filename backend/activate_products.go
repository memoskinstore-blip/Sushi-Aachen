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
	
	var total, active int
	err = db.QueryRow("SELECT COUNT(*) FROM products").Scan(&total)
	if err != nil {
		log.Fatal(err)
	}
	
	err = db.QueryRow("SELECT COUNT(*) FROM products WHERE is_active = TRUE").Scan(&active)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("总商品数: %d\n", total)
	fmt.Printf("活跃商品(is_active=TRUE): %d\n", active)
	
	// 如果有非活跃商品，更新它们
	if total > active {
		fmt.Printf("\n发现 %d 个非活跃商品，正在更新...\n", total-active)
		
		result, err := db.Exec("UPDATE products SET is_active = TRUE WHERE is_active = FALSE OR is_active IS NULL")
		if err != nil {
			log.Fatal(err)
		}
		
		affected, _ := result.RowsAffected()
		fmt.Printf("已更新 %d 个商品为活跃状态\n", affected)
		
		// 重新统计
		err = db.QueryRow("SELECT COUNT(*) FROM products WHERE is_active = TRUE").Scan(&active)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("\n更新后活跃商品数: %d\n", active)
	}
}