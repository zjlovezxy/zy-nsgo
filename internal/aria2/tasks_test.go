package aria2

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListAndManageTasks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req rpcRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "aria2.tellActive":
			_, _ = w.Write([]byte(`{"id":"1","jsonrpc":"2.0","result":[{"gid":"g1","status":"active","totalLength":"1000","completedLength":"500","downloadSpeed":"102400","files":[{"path":"/downloads/demo.mp4"}]}]}`))
		case "aria2.tellWaiting":
			_, _ = w.Write([]byte(`{"id":"2","jsonrpc":"2.0","result":[]}`))
		case "aria2.tellStopped":
			_, _ = w.Write([]byte(`{"id":"3","jsonrpc":"2.0","result":[{"gid":"g2","status":"complete","totalLength":"2000","completedLength":"2000","downloadSpeed":"0","files":[{"path":"/downloads/done.mp4"}]}]}`))
		default:
			_, _ = w.Write([]byte(`{"id":"4","jsonrpc":"2.0","result":"OK"}`))
		}
	}))
	defer srv.Close()

	c := NewClient()
	cfg := Config{RPCURL: srv.URL}
	tasks, err := c.ListTasks(context.Background(), cfg)
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	if tasks[0].FileName != "demo.mp4" || tasks[0].Progress() != 50 {
		t.Fatalf("unexpected first task: %+v", tasks[0])
	}
	if err := c.Pause(context.Background(), cfg, "g1"); err != nil {
		t.Fatalf("Pause: %v", err)
	}
	if err := c.Unpause(context.Background(), cfg, "g1"); err != nil {
		t.Fatalf("Unpause: %v", err)
	}
	if err := c.Remove(context.Background(), cfg, "g2"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
}
