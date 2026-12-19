package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type Input struct {
	Text string `json:"text"`
}
type Output struct {
	Count int `json:"count"`
}

func countText(ctx context.Context, req *mcp.CallToolRequest, in Input) (*mcp.CallToolResult, Output, error) {
	if in.Text == "" || len(in.Text) > 4096 {
		return nil, Output{}, errors.New("请提供 1 至 4096 字节的文本")
	}
	token := os.Getenv("COUNT_API_TOKEN")
	if token == "" {
		return nil, Output{}, errors.New("缺少服务凭据")
	}
	data, err := json.Marshal(in)
	if err != nil {
		return nil, Output{}, err
	}
	r, err := http.NewRequestWithContext(ctx, "POST",
		"https://api.example.invalid/count", bytes.NewReader(data))
	if err != nil {
		return nil, Output{}, err
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: 5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(r)
	if err != nil {
		return nil, Output{}, errors.New("业务接口连接失败")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, Output{}, errors.New(resp.Status)
	}
	var result struct {
		Count *int `json:"count"`
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4097))
	if err != nil || len(raw) > 4096 || json.Unmarshal(raw, &result) != nil ||
		result.Count == nil || *result.Count < 0 {
		return nil, Output{}, errors.New("业务接口返回格式无效")
	}
	return nil, Output{Count: *result.Count}, nil
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{Name: "text-counter", Version: "1.0.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "count_text", Description: "计算文本的 Unicode 码点数"}, countText)
	handler := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true},
	)
	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "127.0.0.1:18769" || r.Header.Get("Origin") != "" {
			http.Error(w, "仅限本机客户端", http.StatusForbidden)
			return
		}
		handler.ServeHTTP(w, r)
	})
	srv := &http.Server{Addr: "127.0.0.1:18769", Handler: mux,
		ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
