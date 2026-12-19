package main

import (
	"context"
	"errors"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"log"
	"net/http"
	"time"
	"unicode/utf8"
)

type Input struct {
	Text string `json:"text"`
}
type Output struct {
	Count int `json:"count"`
}

func countText(ctx context.Context, req *mcp.CallToolRequest, in Input) (*mcp.CallToolResult, Output, error) {
	if in.Text == "" {
		return nil, Output{}, errors.New("文本不能为空")
	}
	return nil, Output{Count: utf8.RuneCountInString(in.Text)}, nil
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
