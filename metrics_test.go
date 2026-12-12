package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestMetricsHealthz(t *testing.T) {
	server, err := handleMetrics(context.Background(), "127.0.0.1:0", prometheus.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(server.Stop)

	response := httptest.NewRecorder()
	server.srv.Handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusOK {
		t.Errorf("GET /healthz: got status %d, want %d", response.Code, http.StatusOK)
	}

	response = httptest.NewRecorder()
	server.srv.Handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if response.Code != http.StatusOK {
		t.Errorf("GET /metrics: got status %d, want %d", response.Code, http.StatusOK)
	}

	response = httptest.NewRecorder()
	server.srv.Handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/healthz", nil))
	if response.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /healthz: got status %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
}
