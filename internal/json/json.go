package json

import (
	"encoding/json"
	"net/http"
)

func Write(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
