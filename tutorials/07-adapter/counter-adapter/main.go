package main

import (
	"context"
	"errors"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Input struct {
	Text string `json:"text"`
}
type Output struct {
	Count int `json:"count"`
}

func countText(ctx context.Context, req *mcp.CallToolRequest, in Input) (*mcp.CallToolResult, Output, error) {
	if in.Text == "" || strings.ContainsAny(in.Text, "\r\n") || len(in.Text) > 4096 {
		return nil, Output{}, errors.New("请提供不超过 4096 字节的单行文本")
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, Output{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	script := filepath.Join(filepath.Dir(exe), "count.py")
	cmd := exec.CommandContext(ctx, "python", script)
	cmd.Stdin = strings.NewReader(in.Text + "\n")
	raw, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, Output{}, ctx.Err()
	}
	if err != nil {
		return nil, Output{}, errors.New("请检查 Python 环境和 count.py")
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil || n < 0 {
		return nil, Output{}, errors.New("计数结果无效")
	}
	return nil, Output{Count: n}, nil
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{Name: "text-counter", Version: "1.0.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "count_text", Description: "计算文本的 Unicode 码点数"}, countText)
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
