package main

import (
	"bytes"
	"fmt"
	"net/http"
	"sync"
	"time"
)

func main() {
	// Configuración del ataque
	url := "http://localhost:8080/orders"
	concurrentRequests := 20 // 20 personas intentando comprar a la vez
	sku := "IPHONE-15"
	quantity := 1 // Cada uno quiere 1 iPhone

	// JSON body: {"sku": "IPHONE-15", "quantity": 1}
	jsonBody := []byte(fmt.Sprintf(`{"sku": "%s", "quantity": %d}`, sku, quantity))

	var wg sync.WaitGroup
	wg.Add(concurrentRequests)

	fmt.Printf("⚔️  INICIANDO ATAQUE: %d intentos de compra simultáneos...\n", concurrentRequests)
	startTime := time.Now()

	// Contadores de resultados (protegidos por Mutex para contar bien en el test)
	var successCount, failCount int
	var mu sync.Mutex

	for i := 0; i < concurrentRequests; i++ {
		go func(id int) {
			defer wg.Done()

			// Realizar la petición HTTP POST
			resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonBody))
			if err != nil {
				fmt.Printf("Error request %d: %v\n", id, err)
				return
			}
			defer resp.Body.Close()

			// Analizar respuesta
			mu.Lock()
			if resp.StatusCode == 200 {
				successCount++
				fmt.Printf("✅ Cliente %d: ¡COMPRÓ!\n", id)
			} else {
				failCount++
				fmt.Printf("❌ Cliente %d: Falló (%s)\n", id, resp.Status)
			}
			mu.Unlock()
		}(i)
	}

	// Esperar a que terminen todos los hilos
	wg.Wait()
	duration := time.Since(startTime)

	fmt.Println("\n------------------------------------------------")
	fmt.Printf("🏁 RESUMEN DEL ATAQUE (Duración: %v)\n", duration)
	fmt.Printf("✅ Ventas Exitosas: %d\n", successCount)
	fmt.Printf("❌ Ventas Fallidas: %d\n", failCount)
	fmt.Println("------------------------------------------------")
}