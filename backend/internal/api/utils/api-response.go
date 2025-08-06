package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type JsonError struct {
	StatusCode int `json:"status_code"`
	Message    any `json:"message"`
}

func (j JsonError) Error() string {
	return j.Message.(string)
}

func OK(w http.ResponseWriter, payload any) {
	writeJSON(w, http.StatusOK, payload)
}

func NotFound(w http.ResponseWriter, resource string) {
	writeJSON(w, http.StatusNotFound, JsonError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("%s not found", resource),
	})
}

func BadRequest(w http.ResponseWriter, payload any) {
	writeJSON(w, http.StatusBadRequest, JsonError{
		StatusCode: http.StatusBadRequest,
		Message:    payload,
	})
}

func InternalServerError(w http.ResponseWriter, payload any) {
	writeJSON(w, http.StatusInternalServerError, JsonError{
		StatusCode: http.StatusInternalServerError,
		Message:    payload,
	})
}

func Unauthorised(w http.ResponseWriter, payload any) {
	writeJSON(w, http.StatusUnauthorized, JsonError{
		StatusCode: http.StatusUnauthorized,
		Message:    payload,
	})
}

func writeJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	err := json.NewEncoder(w).Encode(data)
	if err != nil{
		log.Print("Error writing JSON", err)
	}
}
