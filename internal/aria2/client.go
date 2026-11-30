package aria2

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

// DefaultRPCURL is the standard local Aria2 JSON-RPC endpoint.
const DefaultRPCURL = "http://127.0.0.1:6800/jsonrpc"

// Config holds connection settings for an Aria2 JSON-RPC server.
type Config struct {
	RPCURL string
	Secret string
	Dir    string
}

// Client sends JSON-RPC 2.0 requests to an Aria2 daemon.
type Client struct {
	HTTP *http.Client
}

// NewClient constructs an Aria2 JSON-RPC client with sensible timeouts.
func NewClient() *Client {
	return &Client{
		HTTP: &http.Client{Timeout: 10 * time.Second},
	}
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      string `json:"id"`
	Method  string `json:"method"`
	Params  []any  `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	ID     string          `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *rpcError       `json:"error"`
}

// GetVersion calls aria2.getVersion to verify connectivity and returns the server version string.
func (c *Client) GetVersion(ctx context.Context, cfg Config) (string, error) {
	var params []any
	if secret := strings.TrimSpace(cfg.Secret); secret != "" {
		params = append(params, "token:"+secret)
	}
	raw, err := c.call(ctx, cfg.RPCURL, "aria2.getVersion", params)
	if err != nil {
		return "", err
	}
	var res struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return "", fmt.Errorf("decode aria2 version: %w", err)
	}
	return res.Version, nil
}

// AddURI pushes a download URL to Aria2 via aria2.addUri and returns the created task GID.
func (c *Client) AddURI(ctx context.Context, cfg Config, rawURL, filename string) (string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return "", errors.New("下载链接为空")
	}

	var params []any
	if secret := strings.TrimSpace(cfg.Secret); secret != "" {
		params = append(params, "token:"+secret)
	}
	params = append(params, []string{rawURL})

	opts := map[string]string{}
	if dir := strings.TrimSpace(cfg.Dir); dir != "" {
		opts["dir"] = dir
	}
	if out := strings.TrimSpace(filename); out != "" {
		opts["out"] = out
	}
	if len(opts) > 0 {
		params = append(params, opts)
	}

	raw, err := c.call(ctx, cfg.RPCURL, "aria2.addUri", params)
	if err != nil {
		return "", err
	}
	var gid string
	if err := json.Unmarshal(raw, &gid); err != nil {
		return "", fmt.Errorf("decode aria2 gid: %w", err)
	}
	return gid, nil
}

func (c *Client) call(ctx context.Context, rpcURL, method string, params []any) (json.RawMessage, error) {
	rpcURL = strings.TrimSpace(rpcURL)
	if rpcURL == "" {
		return nil, errors.New("请先在设置中填写 Aria2 RPC 地址")
	}
	if !strings.HasPrefix(rpcURL, "http://") && !strings.HasPrefix(rpcURL, "https://") {
		return nil, errors.New("Aria2 RPC 地址必须以 http:// 或 https:// 开头")
	}

	payload := rpcRequest{
		JSONRPC: "2.0",
		ID:      fmt.Sprintf("zy-nsgo-%d", time.Now().UnixNano()),
		Method:  method,
		Params:  params,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, rpcURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}

	var rpcResp rpcResponse
	if err := json.Unmarshal(respBody, &rpcResp); err != nil {
		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
		}
		return nil, fmt.Errorf("解析 Aria2 响应失败: %w", err)
	}
	if rpcResp.Error != nil {
		return nil, fmt.Errorf("Aria2 错误 (%d): %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return rpcResp.Result, nil
}

// SanitizeFilename builds a filesystem-safe filename from vodName, epName, and the URL extension.
func SanitizeFilename(vodName, epName, rawURL string) string {
	base := strings.TrimSpace(vodName)
	ep := strings.TrimSpace(epName)
	if base != "" && ep != "" {
		base = base + "-" + ep
	} else if base == "" {
		base = ep
	}
	if base == "" {
		return ""
	}

	replacer := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
		"\n", " ",
		"\r", " ",
	)
	base = strings.TrimSpace(replacer.Replace(base))

	ext := ""
	if u, err := url.Parse(rawURL); err == nil {
		if e := strings.ToLower(path.Ext(u.Path)); len(e) > 1 && len(e) <= 6 {
			ext = e
		}
	}
	if ext != "" && !strings.HasSuffix(strings.ToLower(base), ext) {
		base += ext
	}
	return base
}
