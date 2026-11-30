package cms

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestCheckSites(t *testing.T) {
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":1,"class":[{"type_id":1,"type_name":"电影"}]}`))
	}))
	defer okSrv.Close()

	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`internal error`))
	}))
	defer failSrv.Close()

	client := NewClient()
	sites := []Site{
		{Key: "ok-site", Name: "OK", API: okSrv.URL, Active: true},
		{Key: "fail-site", Name: "Fail", API: failSrv.URL, Active: true},
	}

	var callbackCount int32
	results := client.CheckSites(context.Background(), sites, 2, 3*time.Second, func(res SiteCheckResult) {
		atomic.AddInt32(&callbackCount, 1)
	})

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if atomic.LoadInt32(&callbackCount) != 2 {
		t.Fatalf("expected 2 callbacks, got %d", callbackCount)
	}
	if results[0].Status != HealthOK {
		t.Fatalf("expected ok-site to be HealthOK, got %+v", results[0])
	}
	if results[1].Status != HealthFailed {
		t.Fatalf("expected fail-site to be HealthFailed, got %+v", results[1])
	}
}
