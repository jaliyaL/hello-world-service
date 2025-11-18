package hello

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode"
)

type Response struct {
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

func HelloWorldHandler(w http.ResponseWriter, r *http.Request) {
	// Set content type to JSON
	w.Header().Set("Content-Type", "application/json")

	//get name parameter
	name := strings.TrimSpace(r.URL.Query().Get("name"))

	// validate empty name
	if name == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Error: "Invalid Input"})
		return
	}

	firstChar := rune(name[0])

	// Check if the first character is a letter
	if !unicode.IsLetter(firstChar) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Error: "Invalid Input"})
		return
	}

	firstChar = unicode.ToLower(firstChar)

	// Check alphabet range
	if firstChar >= 'a' && firstChar <= 'm' {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(Response{Message: "Hello " + name})
		return
	}

	if firstChar >= 'n' && firstChar <= 'z' {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{Error: "Invalid Input"})
		return
	}
}
