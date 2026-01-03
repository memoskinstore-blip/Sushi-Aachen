package main

import (
	"database/sql"
	"encoding/json"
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

	// Define products to seed
	products := []struct {
		id             int
		name           string
		description    string
		originalPrice  float64
		seckillPrice   *float64
		stockStatus    string
		activityType   string
		stock          int
	}{
		{1, "Lachs Sashimi", "Fresh salmon sashimi - 8 pieces", 12.90, nil, "IN_STOCK", "", 50},
		{2, "Tuna Sashimi", "Fresh tuna sashimi - 8 pieces", 14.90, nil, "IN_STOCK", "", 30},
		{3, "Salmon Roll", "Salmon avocado roll - 8 pieces", 10.90, nil, "IN_STOCK", "", 40},
		{4, "California Roll", "Crab stick avocado cucumber - 8 pieces", 9.90, nil, "IN_STOCK", "", 45},
		{5, "Dragon Roll", "Eel avocado cucumber - 8 pieces", 13.90, nil, "IN_STOCK", "", 25},
		{6, "Spicy Tuna Roll", "Spicy tuna mayo - 8 pieces", 11.90, nil, "IN_STOCK", "", 35},
		{7, "Ebi Tempura", "Fried shrimp - 6 pieces", 11.90, nil, "IN_STOCK", "", 20},
		{8, "Miso Soup", "Traditional miso soup", 3.90, nil, "IN_STOCK", "", 100},
		{9, "Edamame", "Steamed soybeans with salt", 4.90, nil, "IN_STOCK", "", 80},
		{10, "Gyoza", "Pan-fried dumplings - 6 pieces", 7.90, nil, "IN_STOCK", "", 30},
	}

	// Insert products
	for _, p := range products {
		nameJSON, _ := json.Marshal(map[string]string{
			"de": p.name,
			"en": p.name,
			"zh": p.name,
		})
		descJSON, _ := json.Marshal(map[string]string{
			"de": p.description,
			"en": p.description,
			"zh": p.description,
		})

		var seckillPrice interface{}
		if p.seckillPrice != nil {
			seckillPrice = *p.seckillPrice
		} else {
			seckillPrice = nil
		}

		var activityEndTime interface{}
		if p.activityType != "" {
			activityEndTime = nil // Will be set when starting activity
		} else {
			activityEndTime = nil
		}

		_, err := db.Exec(`
			INSERT INTO products (
				id, name, description, original_price, seckill_price,
				stock_status, activity_type, activity_end_time, stock, images, is_active
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			ON CONFLICT (id) DO UPDATE SET
				name = EXCLUDED.name,
				description = EXCLUDED.description,
				original_price = EXCLUDED.original_price,
				seckill_price = EXCLUDED.seckill_price,
				stock_status = EXCLUDED.stock_status,
				activity_type = EXCLUDED.activity_type,
				activity_end_time = EXCLUDED.activity_end_time,
				stock = EXCLUDED.stock,
				is_active = EXCLUDED.is_active
		`,
			p.id, string(nameJSON), string(descJSON), p.originalPrice, seckillPrice,
			p.stockStatus, p.activityType, activityEndTime, p.stock, "[]", true)

		if err != nil {
			log.Printf("Failed to insert product %d: %v", p.id, err)
		} else {
			fmt.Printf("Inserted/Updated product: %s (ID=%d)\n", p.name, p.id)
		}
	}

	fmt.Println("\n=== Verification ===")
	var count int
	db.QueryRow("SELECT COUNT(*) FROM products WHERE is_active = TRUE").Scan(&count)
	fmt.Printf("Total active products: %d\n", count)

	// Show all products
	fmt.Println("\nAll products in database:")
	rows, _ := db.Query("SELECT id, name, is_active FROM products ORDER BY id")
	for rows.Next() {
		var id int
		var name string
		var isActive bool
		rows.Scan(&id, &name, &isActive)
		fmt.Printf("  ID=%d: %s (active=%v)\n", id, name, isActive)
	}
}