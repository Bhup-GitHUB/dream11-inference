package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDemoCausalFlow(t *testing.T) {
	server := NewServer(Config{StartedAt: time.Now().UTC()})
	routes := server.Routes()

	seedReq := httptest.NewRequest(http.MethodPost, "/v1/demo/seed", nil)
	seedResp := httptest.NewRecorder()
	routes.ServeHTTP(seedResp, seedReq)
	if seedResp.Code != http.StatusOK {
		t.Fatalf("seed status = %d", seedResp.Code)
	}

	body := bytes.NewBufferString(`{"name":"Impact of deposit failure on wallet spend"}`)
	createReq := httptest.NewRequest(http.MethodPost, "/v1/causal/jobs", body)
	createResp := httptest.NewRecorder()
	routes.ServeHTTP(createResp, createReq)
	if createResp.Code != http.StatusAccepted {
		t.Fatalf("create status = %d", createResp.Code)
	}

	var created map[string]any
	if err := json.NewDecoder(createResp.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}

	id, ok := created["id"].(string)
	if !ok || id == "" {
		t.Fatalf("missing job id: %#v", created)
	}

	var fetched map[string]any
	for i := 0; i < 20; i++ {
		getReq := httptest.NewRequest(http.MethodGet, "/v1/causal/jobs/"+id, nil)
		getResp := httptest.NewRecorder()
		routes.ServeHTTP(getResp, getReq)
		if getResp.Code != http.StatusOK {
			t.Fatalf("get status = %d", getResp.Code)
		}
		fetched = map[string]any{}
		if err := json.NewDecoder(getResp.Body).Decode(&fetched); err != nil {
			t.Fatal(err)
		}
		if fetched["status"] == "completed" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	if fetched["status"] != "completed" {
		t.Fatalf("job did not complete: %#v", fetched)
	}
	if fetched["estimated_impact"].(float64) >= 0 {
		t.Fatalf("expected negative impact, got %#v", fetched["estimated_impact"])
	}
}
