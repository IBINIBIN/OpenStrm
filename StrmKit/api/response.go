// Package api provides unified HTTP response encoding for the OpenStrm REST API.
//
// Every JSON response follows the same envelope:
//
//	{
//	  "code":    0,          // business code; 0 means success
//	  "message": "ok",       // human-readable summary
//	  "data":    {...}       // payload; omitted on error
//	}
//
// Callers should inspect the code field rather than HTTP status alone.
package api

import (
	"encoding/json"
	"net/http"
)

// Predefined business codes.
const (
	CodeOK       = 0     // success
	CodeNotFound = 40401 // requested resource does not exist
	CodeInvalid  = 40001 // invalid request parameters
	CodeConflict = 40901 // resource conflict (e.g. duplicate name)
	CodeInternal = 50001 // unexpected internal error
)

// codeText maps codes to default human-readable messages.
var codeText = map[int]string{
	CodeOK:       "ok",
	CodeNotFound: "not found",
	CodeInvalid:  "invalid request",
	CodeConflict: "conflict",
	CodeInternal: "internal error",
}

// Response is the unified JSON envelope for every API response.
type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// OK builds a successful response with optional data.
func OK(data any) *Response {
	return &Response{Code: CodeOK, Message: codeText[CodeOK], Data: data}
}

// Error builds an error response with the given business code and a
// human-readable detail string. If msg is empty the default text for the
// code is used.
func Error(code int, msg string) *Response {
	if msg == "" {
		msg = codeText[code]
	}
	return &Response{Code: code, Message: msg}
}

// WriteJSON serializes r as JSON and writes it to w with the appropriate
// HTTP status code derived from the business code.
func (r *Response) WriteJSON(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")

	status := http.StatusOK
	switch {
	case r.Code == CodeNotFound:
		status = http.StatusNotFound
	case r.Code == CodeInvalid:
		status = http.StatusBadRequest
	case r.Code == CodeConflict:
		status = http.StatusConflict
	case r.Code == CodeInternal:
		status = http.StatusInternalServerError
	}
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(r)
}
