package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const proxyBackendName = "llama-1"
const idleTimeout = 30 * time.Second

// Non-streaming responses send headers only when the whole answer is done.
var streamClient = newProxyClient(30 * time.Second)
var nonStreamClient = newProxyClient(5 * time.Minute)

func newProxyClient(headerTimeout time.Duration) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = headerTimeout
	return &http.Client{Transport: transport}
}

func handleChatCompletions(c *gin.Context, config Config) {
	var backend Backend
	found := false
	for _, b := range config.Backends {
		if b.Name == proxyBackendName {
			backend = b
			found = true
		}
	}
	if !found {
		writeOpenAIError(c, http.StatusInternalServerError, "backend "+proxyBackendName+" is not in the config", "gateway_error")
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		writeOpenAIError(c, http.StatusBadRequest, "could not read request body", "invalid_request_error")
		return
	}
	var parsed struct {
		Stream bool `json:"stream"`
	}
	// Invalid JSON is left for the backend to reject.
	_ = json.Unmarshal(body, &parsed)

	client := nonStreamClient
	if parsed.Stream {
		client = streamClient
	}

	// Cancelled when the client disconnects or the idle timer fires.
	ctx, cancel := context.WithCancel(c.Request.Context())
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, backend.URL+c.Request.URL.Path, bytes.NewReader(body))
	if err != nil {
		writeOpenAIError(c, http.StatusInternalServerError, "could not build backend request", "gateway_error")
		return
	}
	req.Header.Set("Content-Type", c.GetHeader("Content-Type"))

	resp, err := client.Do(req)
	if err != nil {
		if c.Request.Context().Err() != nil {
			log.Printf("proxy backend=%s client_disconnected=true (before response)", backend.Name)
			return
		}
		log.Printf("proxy backend=%s error: %v", backend.Name, err)
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			writeOpenAIError(c, http.StatusGatewayTimeout, "backend "+backend.Name+" timed out", "timeout_error")
		} else {
			writeOpenAIError(c, http.StatusBadGateway, "backend "+backend.Name+" is unreachable", "backend_error")
		}
		return
	}
	defer resp.Body.Close()

	streamed := strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream")
	c.Header("Content-Type", resp.Header.Get("Content-Type"))
	c.Status(resp.StatusCode)

	idleTimer := time.AfterFunc(idleTimeout, cancel)
	defer idleTimer.Stop()

	buf := make([]byte, 4096)
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			idleTimer.Reset(idleTimeout)
			_, writeErr := c.Writer.Write(buf[:n])
			if writeErr != nil {
				break
			}
			if streamed {
				c.Writer.Flush()
			}
		}
		// io.EOF = finished; anything else = cancelled or the backend failed
		if readErr != nil {
			break
		}
	}

	clientDisconnected := c.Request.Context().Err() != nil
	if ctx.Err() != nil && !clientDisconnected {
		log.Printf("proxy backend=%s idle timeout: no data for %s", backend.Name, idleTimeout)
	}
	log.Printf("proxy backend=%s status=%d streamed=%t client_disconnected=%t",
		backend.Name, resp.StatusCode, streamed, clientDisconnected)
}

// OpenAI's error shape, so client libraries show the message.
func writeOpenAIError(c *gin.Context, status int, message string, errorType string) {
	c.JSON(status, gin.H{"error": gin.H{"message": message, "type": errorType}})
}
