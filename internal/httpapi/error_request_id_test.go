package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestErrorBodyPreservesRequestID(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/v1/operators", strings.NewReader("{"))
	req.Header.Set("X-Request-ID", "client-error-request")
	res := httptest.NewRecorder()
	New(nil, nil).Handler().ServeHTTP(res, req)
	var body map[string]any
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	requestID, _ := body["request_id"].(string)
	if nested, ok := body["error"].(map[string]any); ok {
		requestID, _ = nested["request_id"].(string)
	}
	if requestID != "client-error-request" {
		t.Fatalf("header=%q body=%+v", res.Header().Get("X-Request-ID"), body)
	}
}
