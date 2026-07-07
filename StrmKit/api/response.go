// Package api provides unified HTTP response encoding for the OpenStrm REST API.
//
// Every JSON response follows the same envelope:
//
//	{
//	  "code":    0,          // business code; 0 means success
//	  "message": "ok",       // human-readable summary
//	  "data":    {...}       // payload; null on error
//	}
//
// Callers should inspect the code field rather than HTTP status alone.
package api

import (
	"encoding/json"
	"net/http"
)

// Predefined business error codes.
const (
	ErrCodeOK         = 0
	ErrCodeNotFound   = 40001
	ErrCodeValidation = 40002
	ErrCodeDisabled   = 40003
	ErrCodeEngine     = 50001
	ErrCodeInternal   = 50002
)

// Response is the unified JSON envelope for every API response.
type Response struct {
	Code    int    `json:"code"`
	Data    any    `json:"data"`
	Message string `json:"message"`
}

// writeJSON serializes resp as JSON and writes it to w with the given HTTP
// status code and Content-Type header.
func writeJSON(w http.ResponseWriter, status int, resp Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(resp)
}

// writeOK sends a 200 OK response with the given data payload.
func writeOK(w http.ResponseWriter, data any) {
	writeJSON(w, 200, Response{Code: ErrCodeOK, Data: data, Message: "ok"})
}

// writeError sends an error response with the given HTTP status, business
// error code, and human-readable message.
func writeError(w http.ResponseWriter, status int, code int, message string) {
	writeJSON(w, status, Response{Code: code, Data: nil, Message: message})
}
