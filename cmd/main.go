package main

import (
	"flag"
	"fmt"
	"net/http"
	"sync"
	"time"
)

func main() {
	url := flag.String("url", "", "URL do serviço a ser testado")
	requests := flag.Int("requests", 1, "Número total de requests")
	concurrency := flag.Int("concurrency", 1, "Número de chamadas simultâneas")
	flag.Parse()

	if *url == "" || *requests < 1 || *concurrency < 1 {
		fmt.Println("Parâmetros inválidos. Use --url, --requests, --concurrency.")
		return
	}

	start := time.Now()
	var wg sync.WaitGroup
	results := make(chan int, *requests)

	for i := 0; i < *concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				idx := -1
				// Sincronização simples para distribuir requests
				if idx = getNextRequest(results, *requests); idx == -1 {
					return
				}
				resp, err := http.Get(*url)
				if err != nil {
					results <- -1
					continue
				}
				results <- resp.StatusCode
				resp.Body.Close()
			}
		}()
	}

	wg.Wait()
	close(results)

	total := 0
	ok := 0
	statusDist := make(map[int]int)
	for code := range results {
		total++
		if code == 200 {
			ok++
		}
		statusDist[code]++
	}
	duration := time.Since(start)

	fmt.Println("Relatório de Teste de Carga:")
	fmt.Printf("Tempo total: %v\n", duration)
	fmt.Printf("Total de requests: %d\n", total)
	fmt.Printf("Requests com status 200: %d\n", ok)
	fmt.Println("Distribuição de status:")
	for code, count := range statusDist {
		fmt.Printf("  %d: %d\n", code, count)
	}
}

var reqIdx = 0
var reqMu sync.Mutex

func getNextRequest(results chan int, max int) int {
	reqMu.Lock()
	defer reqMu.Unlock()
	if reqIdx >= max {
		return -1
	}
	idx := reqIdx
	reqIdx++
	return idx
}
