package main

import (
	"context"
	"errors"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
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
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
