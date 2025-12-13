package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

func main() {
	totalAttacks := 1000
	url := "http://localhost:8000/purchase"

	var wg sync.WaitGroup

	successCount := 0
	failCount := 0
	var mtx sync.Mutex

	fmt.Printf("🔥 MEMULAI SERANGAN %d REQUEST KE %s...\n", totalAttacks, url)
	startTime := time.Now()

	for i := 0; i < totalAttacks; i++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			payload := map[string]interface{}{
				"user_id":    1,
				"product_id": 1,
			}
			jsonBody, _ := json.Marshal(payload)

			resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonBody))
			if err != nil {
				fmt.Printf("Request Error: %v\n", err)
				return
			}
			defer resp.Body.Close()

			io.Copy(io.Discard, resp.Body)

			mtx.Lock()
			if resp.StatusCode == 200 {
				successCount++
			} else {
				failCount++
			}
			mtx.Unlock()
		}(i)
	}

	wg.Wait()
	duration := time.Since(startTime)

	fmt.Println("\n========================================")
	fmt.Printf("🏁 SERANGAN SELESAI DALAM %v\n", duration)
	fmt.Printf("✅ Berhasil Beli: %d\n", successCount)
	fmt.Printf("❌ Gagal Beli: %d\n", failCount)
	fmt.Println("========================================")
	fmt.Println("👉 SEKARANG CEK DATABASE! APAKAH STOK 0 ATAU MINUS?")
}
