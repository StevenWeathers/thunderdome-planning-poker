package web

import (
	"encoding/json"
	"net/http"
)

// Response is the body of every REST API response
type Response struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Data    any    `json:"data" swaggertype:"object"`
	Meta    any    `json:"meta" swaggertype:"object"`
}

// Pagination is the meta of a paged result
type Pagination struct {
	Count  int `json:"count"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// Success writes a successful response including any data and meta
func Success(w http.ResponseWriter, code int, data any, meta any) {
	result := &Response{
		Success: true,
		Data:    map[string]any{},
		Meta:    map[string]any{},
	}

	if meta != nil {
		result.Meta = meta
	}

	if data != nil {
		result.Data = data
	}

	write(w, code, result)
}

// Failure writes an error with its status code. Only an application Error's message reaches the client.
func Failure(w http.ResponseWriter, code int, err error) {
	write(w, code, &Response{
		Error: ErrorMessage(err),
		Data:  map[string]any{},
		Meta:  map[string]any{},
	})
}

func write(w http.ResponseWriter, code int, result *Response) {
	response, _ := json.Marshal(result)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
