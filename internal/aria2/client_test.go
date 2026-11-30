package aria2

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientGetVersionAndAddURI(t *testing.T) {
	var lastReq rpcRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		if err := json.NewDecoder(r.Body).Decode(&lastReq); err != nil {
			t.Errorf("decode request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch lastReq.Method {
		case "aria2.getVersion":
			_, _ = w.Write([]byte(`{"id":"1","jsonrpc":"2.0","result":{"version":"1.37.0"}}`))
		case "aria2.addUri":
			_, _ = w.Write([]byte(`{"id":"2","jsonrpc":"2.0","result":"2089b05ecca3d829"}`))
		default:
			_, _ = w.Write([]byte(`{"id":"3","jsonrpc":"2.0","error":{"code":1,"message":"unknown method"}}`))
		}
	}))
	defer srv.Close()

	client := NewClient()
	cfg := Config{
		RPCURL: srv.URL,
		Secret: "mysecret",
		Dir:    "/downloads",
	}

	ver, err := client.GetVersion(context.Background(), cfg)
	if err != nil {
		t.Fatalf("GetVersion failed: %v", err)
	}
	if ver != "1.37.0" {
		t.Fatalf("expected version 1.37.0, got %q", ver)
	}
	if len(lastReq.Params) != 1 || lastReq.Params[0] != "token:mysecret" {
		t.Fatalf("unexpected getVersion params: %#v", lastReq.Params)
	}

	gid, err := client.AddURI(context.Background(), cfg, "https://example.com/video.mp4", "movie-ep1.mp4")
	if err != nil {
		t.Fatalf("AddURI failed: %v", err)
	}
	if gid != "2089b05ecca3d829" {
		t.Fatalf("expected gid 2089b05ecca3d829, got %q", gid)
	}
	if len(lastReq.Params) != 3 {
		t.Fatalf("expected 3 params for addUri, got %#v", lastReq.Params)
	}
	if lastReq.Params[0] != "token:mysecret" {
		t.Fatalf("expected secret token param, got %#v", lastReq.Params[0])
	}
	opts, ok := lastReq.Params[2].(map[string]any)
	if !ok || opts["dir"] != "/downloads" || opts["out"] != "movie-ep1.mp4" {
		t.Fatalf("unexpected addUri options: %#v", lastReq.Params[2])
	}
}

func TestClientRPCError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"id":"1","jsonrpc":"2.0","error":{"code":1,"message":"Unauthorized"}}`))
	}))
	defer srv.Close()

	client := NewClient()
	_, err := client.GetVersion(context.Background(), Config{RPCURL: srv.URL})
	if err == nil || !strings.Contains(err.Error(), "Unauthorized") {
		t.Fatalf("expected Unauthorized error, got %v", err)
	}
}

func TestSanitizeFilename(t *testing.T) {
	got := SanitizeFilename("流浪地球:2", "第01集", "https://cdn.example.com/hls/index.m3u8?token=abc")
	if got != "流浪地球_2-第01集.m3u8" {
		t.Fatalf("unexpected sanitized filename: %q", got)
	}
}
