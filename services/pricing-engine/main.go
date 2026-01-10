package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jezreelh/omni-nexus-core/pricing/internal/domain"
)

func main() {
	// 1. Conexión a DB (Misma instancia, diferente tabla)
	connStr := "postgres://admin:password123@127.0.0.1:5435/omninexus?sslmode=disable"
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 2. Leer precios actuales
	rows, err := db.Query("SELECT sku, base_cost, current_price, competitor_price, min_margin FROM product_pricing")
	if err != nil {
		log.Fatal("Error leyendo DB:", err)
	}
	defer rows.Close()

	fmt.Println("💰 MOTOR DE PRECIOS INICIADO: Analizando Competencia vs Costos...")
	fmt.Println("---------------------------------------------------------------")

	for rows.Next() {
		var p domain.Pricing
		if err := rows.Scan(&p.SKU, &p.BaseCost, &p.CurrentPrice, &p.CompetitorPrice, &p.MinMargin); err != nil {
			log.Println("Error scan:", err)
			continue
		}

		// 3. Ejecutar Algoritmo
		newPrice := p.CalculateNewPrice()

		// 4. Mostrar Resultados
		fmt.Printf("📦 SKU: %s\n", p.SKU)
		fmt.Printf("   ├─ Costo: $%.2f | Margen Min: %.0f%%\n", p.BaseCost, p.MinMargin*100)
		fmt.Printf("   ├─ Competencia: $%.2f\n", p.CompetitorPrice)
		fmt.Printf("   ├─ Precio Actual: $%.2f\n", p.CurrentPrice)
		
		if newPrice != p.CurrentPrice {
			fmt.Printf("   🔥 RECOMENDACIÓN: CAMBIAR PRECIO A $%.2f (Ganancia neta: $%.2f)\n", newPrice, newPrice-p.BaseCost)
		} else {
			fmt.Printf("   ✅ Precio Óptimo mantenido.\n")
		}
		fmt.Println("---------------------------------------------------------------")
	}
}