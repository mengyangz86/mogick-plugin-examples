package main

import (
	"context"
	"example.org/mogick-examples/servers/analysis"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"log"
	"os"
	"path/filepath"
)

func run() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(filepath.Join(filepath.Dir(exe), "..", "examples"))
	if err != nil {
		return err
	}
	defer root.Close()
	return analysis.New(root, len(os.Args) == 2 && os.Args[1] == "compare").Run(context.Background(), &mcp.StdioTransport{})
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
