package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestErrCodeConstants(t *testing.T) {
	tests := []struct {
		got  int
		want int
	}{
		{ErrCodeOK, 0},
		{ErrCodeNotFound, 40001},
		{ErrCodeValidation, 40002},
		{ErrCodeDisabled, 40003},
		{ErrCodeEngine, 50001},
		{ErrCodeInternal, 50002},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("got %d, want %d", tt.got, tt.want)
		}
	}
}

func TestWriteOK_SetsCorrectStatusAndHeaders(t *testing.T) {
	w := httptest.NewRecorder()
	writeOK(w, nil)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
}

func TestWriteOK_BodyContainsData(t *testing.T) {
	w := httptest.NewRecorder()
	writeOK(w, map[string]string{"key": "value"})

	resp := w.Result()
	defer resp.Body.Close()

	var body Response
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal("decode response body:", err)
	}

	if body.Code != ErrCodeOK {
		t.Errorf("code = %d, want %d", body.Code, ErrCodeOK)
	}
	if body.Message != "ok" {
		t.Errorf("message = %q, want %q", body.Message, "ok")
	}
	if body.Data == nil {
		t.Error("data should not be nil when payload is provided")
	}
}

func TestWriteOK_WithNilData(t *testing.T) {
	w := httptest.NewRecorder()
	writeOK(w, nil)

	resp := w.Result()
	defer resp.Body.Close()

	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal("decode response body:", err)
	}

	// "data" key must always be present even when nil.
	if _, ok := body["data"]; !ok {
		t.Error("response must contain 'data' key")
	}
}

func TestWriteError_SetsCorrectStatus(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		code     int
		message  string
		wantHTTP int
	}{
		{"not found", http.StatusNotFound, ErrCodeNotFound, "not found", http.StatusNotFound},
		{"validation", http.StatusBadRequest, ErrCodeValidation, "invalid", http.StatusBadRequest},
		{"disabled", http.StatusForbidden, ErrCodeDisabled, "disabled", http.StatusForbidden},
		{"engine", http.StatusInternalServerError, ErrCodeEngine, "engine error", http.StatusInternalServerError},
		{"internal", http.StatusInternalServerError, ErrCodeInternal, "internal error", http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			writeError(w, tt.status, tt.code, tt.message)

			resp := w.Result()
			defer resp.Body.Close()

			if resp.StatusCode != tt.wantHTTP {
				t.Errorf("HTTP status = %d, want %d", resp.StatusCode, tt.wantHTTP)
			}
			if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
		})
	}
}

func TestWriteError_BodyContainsNullData(t *testing.T) {
	w := httptest.NewRecorder()
	writeError(w, http.StatusBadRequest, ErrCodeValidation, "bad input")

	resp := w.Result()
	defer resp.Body.Close()

	var body Response
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal("decode response body:", err)
	}

	if body.Code != ErrCodeValidation {
		t.Errorf("code = %d, want %d", body.Code, ErrCodeValidation)
	}
	if body.Message != "bad input" {
		t.Errorf("message = %q, want %q", body.Message, "bad input")
	}
	if body.Data != nil {
		t.Error("error response must have nil data")
	}

	// Also verify the raw JSON has "data": null (not omitted).
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal("marshal response:", err)
	}
	var rawMap map[string]any
	if err := json.Unmarshal(raw, &rawMap); err != nil {
		t.Fatal("unmarshal raw JSON:", err)
	}
	if rawMap["data"] != nil {
		t.Error("raw JSON must contain 'data' field set to null")
	}
}

func TestWriteError_DataIsNullNotOmitted(t *testing.T) {
	// Verify that error responses explicitly serialize "data": null
	// rather than omitting the field.
	w := httptest.NewRecorder()
	writeError(w, http.StatusInternalServerError, ErrCodeInternal, "oops")

	resp := w.Result()
	defer resp.Body.Close()

	var rawMap map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&rawMap); err != nil {
		t.Fatal("decode response body:", err)
	}

	if _, ok := rawMap["data"]; !ok {
		t.Error("error response must contain 'data' key in JSON")
	}
	if rawMap["data"] != nil {
		t.Errorf("error response 'data' must be null, got %v", rawMap["data"])
	}
}
