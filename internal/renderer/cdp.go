// Package renderer supervises a headless Chromium instance via Chrome DevTools Protocol (CDP)
// to render the exact React display route into lossless RGBA frames for the DRM presenter.
package renderer

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

type cdpTarget struct {
	ID                   string `json:"id"`
	Type                 string `json:"type"`
	URL                  string `json:"url"`
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

type cdpReq struct {
	ID     int64  `json:"id"`
	Method string `json:"method"`
	Params any    `json:"params,omitempty"`
}

type cdpResp struct {
	ID     int64           `json:"id"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// CDPClient is a minimal synchronous Chrome DevTools Protocol client over WebSocket.
type CDPClient struct {
	conn *websocket.Conn
	mu   sync.Mutex
	seq  atomic.Int64
}

// DialCDP discovers the first page target on localhost:port and connects via WebSocket.
func DialCDP(ctx context.Context, port int) (*CDPClient, error) {
	url := fmt.Sprintf("http://127.0.0.1:%d/json/list", port)
	client := &http.Client{Timeout: 3 * time.Second}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var targets []cdpTarget
	if err := json.NewDecoder(resp.Body).Decode(&targets); err != nil {
		return nil, err
	}
	wsURL := ""
	for _, t := range targets {
		if t.Type == "page" && t.WebSocketDebuggerURL != "" {
			wsURL = t.WebSocketDebuggerURL
			break
		}
	}
	if wsURL == "" {
		return nil, fmt.Errorf("no CDP page target available")
	}

	dialer := websocket.Dialer{
		HandshakeTimeout: 5 * time.Second,
		ReadBufferSize:   1024 * 1024,
		WriteBufferSize:  64 * 1024,
	}
	conn, _, err := dialer.DialContext(ctx, wsURL, nil)
	if err != nil {
		return nil, err
	}
	conn.SetReadLimit(32 * 1024 * 1024)
	return &CDPClient{conn: conn}, nil
}

// Call executes a CDP method and waits for its matching response ID.
func (c *CDPClient) Call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	id := c.seq.Add(1)
	deadline := time.Now().Add(10 * time.Second)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	_ = c.conn.SetWriteDeadline(deadline)
	_ = c.conn.SetReadDeadline(deadline)

	if err := c.conn.WriteJSON(cdpReq{ID: id, Method: method, Params: params}); err != nil {
		return nil, err
	}

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return nil, err
		}
		var r cdpResp
		if err := json.Unmarshal(data, &r); err != nil {
			continue
		}
		if r.ID == 0 {
			// Ignore unsolicited CDP events
			continue
		}
		if r.ID == id {
			if r.Error != nil {
				return nil, fmt.Errorf("CDP %s error %d: %s", method, r.Error.Code, r.Error.Message)
			}
			return r.Result, nil
		}
	}
}

// SetViewport configures the headless browser viewport dimensions at 1x pixel ratio.
func (c *CDPClient) SetViewport(ctx context.Context, width, height int) error {
	_, err := c.Call(ctx, "Emulation.setDeviceMetricsOverride", map[string]any{
		"width":             width,
		"height":            height,
		"deviceScaleFactor": 1,
		"mobile":            false,
	})
	return err
}

// Navigate loads the target URL.
func (c *CDPClient) Navigate(ctx context.Context, targetURL string) error {
	_, err := c.Call(ctx, "Page.navigate", map[string]any{
		"url": targetURL,
	})
	return err
}

// Eval evaluates a JS expression, optionally awaiting returned Promises.
func (c *CDPClient) Eval(ctx context.Context, expression string, awaitPromise bool) (json.RawMessage, error) {
	return c.Call(ctx, "Runtime.evaluate", map[string]any{
		"expression":    expression,
		"awaitPromise":  awaitPromise,
		"returnByValue": true,
	})
}

// CapturePNG takes a lossless PNG screenshot of the current viewport surface.
func (c *CDPClient) CapturePNG(ctx context.Context) ([]byte, error) {
	raw, err := c.Call(ctx, "Page.captureScreenshot", map[string]any{
		"format":      "png",
		"fromSurface": true,
	})
	if err != nil {
		return nil, err
	}
	var res struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(res.Data)
}

// Close closes the underlying WebSocket connection.
func (c *CDPClient) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.Close()
}
