package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleCreateTask(t *testing.T) {
	api := API{}

	payload := map[string]any{
		"title":       "TDD in go",
		"description": "Get hands-on exp with TDD in Go",
		"priority":    8000,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	req := httptest.NewRequest("POST", "/api/v1/tasks", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	handler := http.HandlerFunc(api.handleCreateTask)
	handler.ServeHTTP(rec, req)

	t.Logf("Rec body %s\n", rec.Body.Bytes())

	if rec.Code != http.StatusCreated {
		t.Errorf("Status code differs; got %d | want %d", rec.Code, http.StatusCreated)
	}

	var resBody map[string]any

	err = json.Unmarshal(rec.Body.Bytes(), &resBody)
	if err != nil {
		t.Fatalf("failed to unmarshal response body: %v", err.Error())
	}

	if resBody["title"] != payload["title"] {
		t.Errorf("Title differs; got %s | want %s", resBody["title"], payload["title"])
	}

	if resBody["description"] != payload["description"] {
		t.Errorf(
			"Description differs; got %s | want %s",
			resBody["description"],
			payload["description"],
		)
	}

	if int32(resBody["priority"].(float64)) != payload["priority"] {
		t.Errorf(
			"Priority differs; got %d | want %d",
			int32(resBody["priority"].(float64)),
			payload["priority"],
		)
	}
}
