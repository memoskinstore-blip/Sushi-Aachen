package main

import (
	"database/sql"
	"fmt"
	"log"
	"strconv"
	"strings"

	_ "github.com/lib/pq"
)

func escapeJSON(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	return s
}

func main() {
	smartMenuDB, err := sql.Open("postgres", "host=localhost port=5432 user=postgres password=Clb119520919! dbname=smartmenu sslmode=disable")
	if err != nil {
		log.Fatal("Cannot connect to smartmenu:", err)
	}
	defer smartMenuDB.Close()

	sushiDB, err := sql.Open("postgres", "host=localhost port=5432 user=postgres password=Clb119520919! dbname=sushi sslmode=disable")
	if err != nil {
		log.Fatal("Cannot connect to sushi:", err)
	}
	defer sushiDB.Close()

	// 获取分类映射
	categoryMap := make(map[int]string)
	categoryRows, err := smartMenuDB.Query("SELECT id, name FROM menu_category ORDER BY id")
	if err != nil {
		log.Fatal("Cannot query categories:", err)
	}
	defer categoryRows.Close()

	for categoryRows.Next() {
		var id int
		var name string
		categoryRows.Scan(&id, &name)
		categoryMap[id] = name
	}

	// 清空现有商品
	_, err = sushiDB.Exec("DELETE FROM products")
	if err != nil {
		log.Printf("Warning: Could not clear products: %v", err)
	}

	// 查询菜品数据
	rows, err := smartMenuDB.Query(`
		SELECT id, name, description, price, category_id, image, is_available
		FROM menu_menuitem ORDER BY id
	`)
	if err != nil {
		log.Fatal("Cannot query menu items:", err)
	}
	defer rows.Close()

	fmt.Println("=== 菜品数据预览 ===")
	fmt.Printf("%-3s | %-25s | %-10s | %-20s | %s\n", "ID", "名称", "价格", "分类", "描述")
	fmt.Println(strings.Repeat("-", 80))

	importedCount := 0
	totalCount := 0

	for rows.Next() {
		totalCount++
		var id int
		var name, description string
		var priceBytes []byte
		var categoryID int
		var image sql.NullString
		var isAvailable bool

		err := rows.Scan(&id, &name, &description, &priceBytes, &categoryID, &image, &isAvailable)
		if err != nil {
			log.Printf("Error scanning row %d: %v", id, err)
			continue
		}

		// 解析价格
		var originalPrice float64 = 0.0
		if len(priceBytes) > 0 {
			priceStr := string(priceBytes)
			if p, err := strconv.ParseFloat(priceStr, 64); err == nil {
				originalPrice = p
			}
		}

		// 获取分类名称
		categoryName := "Other"
		if catName, ok := categoryMap[categoryID]; ok {
			categoryName = catName
		}

		// 显示预览
		if totalCount <= 30 {
			descPreview := strings.Split(description, "\n")[0]
			fmt.Printf("%-3d | %-25s | €%-9.2f | %-20s | %s\n", id, name, originalPrice, categoryName, truncate(descPreview, 30))
		}

		// 导入
		if isAvailable {
			// 清理描述中的换行
			if idx := strings.Index(description, "\n"); idx > 0 {
				description = description[:idx]
			}

			escapedName := escapeJSON(name)
			escapedDesc := escapeJSON(description)

			// 使用sprintf格式化为JSON字符串
			nameJSON := fmt.Sprintf(`{"zh": "%s", "de": "%s", "en": "%s"}`, escapedName, escapedName, escapedName)
			descJSON := fmt.Sprintf(`{"zh": "%s", "de": "%s", "en": "%s"}`, escapedDesc, escapedDesc, escapedDesc)

			_, err = sushiDB.Exec(`
				INSERT INTO products (name, description, original_price, stock_status, stock, is_active, created_at, updated_at)
				VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
			`,
				nameJSON,
				descJSON,
				originalPrice,
				"available",
				999,
				true,
			)
			if err != nil {
				log.Printf("Error importing item %d (%s): %v", id, name, err)
			} else {
				importedCount++
			}
		}
	}

	// 获取商品数量
	var productCount int
	sushiDB.QueryRow("SELECT COUNT(*) FROM products").Scan(&productCount)

	fmt.Println("\n=== 导入结果 ===")
	fmt.Printf("扫描菜品: %d\n", totalCount)
	fmt.Printf("成功导入: %d\n", importedCount)
	fmt.Printf("Sushi数据库现有商品: %d\n", productCount)

	// 显示部分导入的商品
	fmt.Println("\n=== 导入商品示例 ===")
	prodRows, _ := sushiDB.Query("SELECT id, name, original_price FROM products LIMIT 10")
	for prodRows.Next() {
		var id int
		var name string
		var price float64
		prodRows.Scan(&id, &name, &price)
		fmt.Printf("%d: %s - €%.2f\n", id, name, price)
	}
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
