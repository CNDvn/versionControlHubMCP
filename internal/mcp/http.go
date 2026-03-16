package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
)

type sseClient struct {
	id     string
	events chan []byte
	done   chan struct{}
}

type HTTPTransport struct {
	server  *Server
	clients map[string]*sseClient
	mu      sync.RWMutex
}

func ServeHTTP(ctx context.Context, server *Server, port string) error {
	transport := &HTTPTransport{
		server:  server,
		clients: make(map[string]*sseClient),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/sse", transport.handleSSE)
	mux.HandleFunc("/message", transport.handleMessage)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdownCtx)
	}()

	log.Printf("Starting MCP server in HTTP mode on :%s", port)
	log.Printf("  SSE endpoint: http://localhost:%s/sse", port)
	log.Printf("  Message endpoint: http://localhost:%s/message", port)
	return srv.ListenAndServe()
}

func (t *HTTPTransport) handleSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	client := &sseClient{
		id:     uuid.New().String(),
		events: make(chan []byte, 64),
		done:   make(chan struct{}),
	}

	t.mu.Lock()
	t.clients[client.id] = client
	t.mu.Unlock()

	defer func() {
		t.mu.Lock()
		delete(t.clients, client.id)
		t.mu.Unlock()
		close(client.done)
	}()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Send the endpoint event so the client knows where to POST messages
	fmt.Fprintf(w, "event: endpoint\ndata: /message?sessionId=%s\n\n", client.id)
	flusher.Flush()

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case data, ok := <-client.events:
			if !ok {
				return
			}
			fmt.Fprintf(w, "event: message\ndata: %s\n\n", data)
			flusher.Flush()
		}
	}
}

func (t *HTTPTransport) handleMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	sessionID := r.URL.Query().Get("sessionId")
	t.mu.RLock()
	client, ok := t.clients[sessionID]
	t.mu.RUnlock()
	if !ok {
		http.Error(w, "invalid session", http.StatusBadRequest)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var req JSONRPCRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "invalid JSON-RPC request", http.StatusBadRequest)
		return
	}

	resp := t.server.HandleRequest(r.Context(), req)

	w.Header().Set("Access-Control-Allow-Origin", "*")

	if resp == nil {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	respData, err := json.Marshal(resp)
	if err != nil {
		log.Printf("Failed to marshal response: %s", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Send response via SSE
	select {
	case client.events <- respData:
	default:
		log.Printf("Client %s event buffer full, dropping message", client.id)
	}

	w.WriteHeader(http.StatusAccepted)
}
