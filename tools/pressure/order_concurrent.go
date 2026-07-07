package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// CreateOrderRequest 创建订单请求体
type CreateOrderRequest struct {
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

// APIResponse 通用响应结构
type APIResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func main() {
	// 命令行参数
	baseURL := flag.String("base_url", "http://localhost:8080", "服务地址")
	token := flag.String("token", "", "JWT token")
	productID := flag.Int64("product_id", 1, "商品 ID")
	quantity := flag.Int("quantity", 1, "每次购买数量")
	concurrency := flag.Int("concurrency", 100, "并发请求数量")

	flag.Parse()

	if *token == "" {
		panic("必须传入 token，例如：-token=xxx")
	}

	var successCount int64
	var failCount int64

	start := time.Now()

	var wg sync.WaitGroup
	wg.Add(*concurrency)

	for i := 0; i < *concurrency; i++ {
		go func(index int) {
			defer wg.Done()

			err := createOrder(*baseURL, *token, *productID, *quantity)
			if err != nil {
				atomic.AddInt64(&failCount, 1)
				fmt.Printf("[失败] index=%d err=%v\n", index, err)
				return
			}

			atomic.AddInt64(&successCount, 1)
			fmt.Printf("[成功] index=%d\n", index)
		}(i)
	}

	wg.Wait()

	cost := time.Since(start)

	fmt.Println("========== 压测结果 ==========")
	fmt.Printf("并发数量：%d\n", *concurrency)
	fmt.Printf("成功数量：%d\n", successCount)
	fmt.Printf("失败数量：%d\n", failCount)
	fmt.Printf("总耗时：%s\n", cost)
}

// createOrder 发送创建订单请求
func createOrder(baseURL string, token string, productID int64, quantity int) error {
	reqBody := CreateOrderRequest{
		ProductID: productID,
		Quantity:  quantity,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(
		http.MethodPost,
		baseURL+"/api/orders",
		bytes.NewReader(bodyBytes),
	)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var apiResp APIResponse
	if err := json.Unmarshal(respBytes, &apiResp); err != nil {
		return fmt.Errorf("响应解析失败: %w, body=%s", err, string(respBytes))
	}

	if apiResp.Code != 0 {
		return fmt.Errorf(apiResp.Message)
	}

	return nil
}
