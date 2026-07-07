package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOK_SetsCorrectFields(t *testing.T) {
	r := OK(nil)
	if r.Code != CodeOK {
		t.Errorf("Code = %d, want %d", r.Code, CodeOK)
	}
	if r.Message != "ok" {
		t.Errorf("Message = %q, want %q", r.Message, "ok")
	}
	if r.Data != nil {
		t.Errorf("Data = %v, want nil", r.Data)
	}
}

func TestOK_WithData(t *testing.T) {
	data := map[string]string{"key": "value"}
	r := OK(data)
	if r.Code != CodeOK {
		t.Errorf("Code = %d, want %d", r.Code, CodeOK)
	}
	if r.Data.(map[string]string)["key"] != "value" {
		t.Errorf("Data = %v, want %v", r.Data, data)
	}
}

func TestError_UsesDefaultMessageWhenEmpty(t *testing.T) {
	r := Error(CodeNotFound, "")
	if r.Code != CodeNotFound {
		t.Errorf("Code = %d, want %d", r.Code, CodeNotFound)
	}
	if r.Message != "not found" {
		t.Errorf("Message = %q, want %q", r.Message, "not found")
	}
}

func TestError_UsesCustomMessage(t *testing.T) {
	r := Error(CodeInvalid, "name is required")
	if r.Message != "name is required" {
		t.Errorf("Message = %q, want %q", r.Message, "name is required")
	}
}

func TestError_KnownCodesHaveDefaultText(t *testing.T) {
	tests := []struct {
		code     int
		wantText string
	}{
		{CodeOK, "ok"},
		{CodeNotFound, "not found"},
		{CodeInvalid, "invalid request"},
		{CodeConflict, "conflict"},
		{CodeInternal, "internal error"},
	}
	for _, tt := range tests {
		r := Error(tt.code, "")
		if r.Message != tt.wantText {
			t.Errorf("Code %d: Message = %q, want %q", tt.code, r.Message, tt.wantText)
		}
	}
}

func TestError_UnknownCodeReturnsEmpty(t *testing.T) {
	r := Error(99999, "")
	if r.Message != "" {
		t.Errorf("Message = %q, want empty for unknown code", r.Message)
	}
}

func TestResponse_WriteJSON_Success(t *testing.T) {
	w := httptest.NewRecorder()
	r := OK(map[string]int{"count": 42})
	r.WriteJSON(w)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal("decode response body:", err)
	}
	if body["code"].(float64) != 0 {
		t.Errorf("code = %v, want 0", body["code"])
	}
}

func TestResponse_WriteJSON_ErrorCodeMapsToHTTPStatus(t *testing.T) {
	tests := []struct {
		code     int
		wantHTTP int
	}{
		{CodeNotFound, http.StatusNotFound},
		{CodeInvalid, http.StatusBadRequest},
		{CodeConflict, http.StatusConflict},
		{CodeInternal, http.StatusInternalServerError},
	}
	for _, tt := range tests {
		w := httptest.NewRecorder()
		Error(tt.code, "").WriteJSON(w)
		resp := w.Result()
		resp.Body.Close()
		if resp.StatusCode != tt.wantHTTP {
			t.Errorf("Code %d: HTTP status = %d, want %d", tt.code, resp.StatusCode, tt.wantHTTP)
		}
	}
}

func TestResponse_JSONMarshaling(t *testing.T) {
	// Verifies that success responses include "data" and error responses omit it.
	okJSON, err := json.Marshal(OK("hello"))
	if err != nil {
		t.Fatal("marshal OK:", err)
	}
	if !strings.Contains(string(okJSON), `"data"`) {
		t.Error("OK response should contain data field")
	}

	errJSON, err := json.Marshal(Error(CodeInternal, "oops"))
	if err != nil {
		t.Fatal("marshal Error:", err)
	}
	if strings.Contains(string(errJSON), `"data"`) {
		t.Error("Error response should omit data field")
	}
}
