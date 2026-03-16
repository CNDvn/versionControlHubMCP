package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
)

func ServeStdio(ctx context.Context, server *Server) error {
	log.Println("Starting MCP server in stdio mode")
	reader := bufio.NewReader(os.Stdin)
	writer := os.Stdout

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		line, err := reader.ReadBytes('\n')
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return fmt.Errorf("reading stdin: %w", err)
		}

		if len(line) == 0 || string(line) == "\n" || string(line) == "\r\n" {
			continue
		}

		var req JSONRPCRequest
		if err := json.Unmarshal(line, &req); err != nil {
			log.Printf("Failed to parse request: %s", err)
			errResp := JSONRPCResponse{
				JSONRPC: "2.0",
				Error: &JSONRPCError{
					Code:    -32700,
					Message: "parse error: " + err.Error(),
				},
			}
			writeJSON(writer, errResp)
			continue
		}

		resp := server.HandleRequest(ctx, req)
		if resp == nil {
			continue // notification, no response
		}

		if err := writeJSON(writer, resp); err != nil {
			log.Printf("Failed to write response: %s", err)
		}
	}
}

func writeJSON(w io.Writer, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "%s\n", data)
	return err
}
