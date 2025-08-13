// handler.go (Inbound HTTP Adapter)

package http

import (
	"encoding/json"
	"hex-user-app/internal/domain/ports"
	"io"
	"net/http"
)

type UserHandler struct {
	service ports.UserService
}

func NewUserHandler(service ports.UserService) *UserHandler {
	return &UserHandler{service: service}
}

// Define a struct to hold request JSON
type RegisterUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Define a response struct
type Response struct {
	Message string `json:"message"`
	UserID  string `json:"user_id,omitempty"` // optional field
}

func (h *UserHandler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	var req RegisterUserRequest

	// Decode request using json.NewDecoder
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if err := h.service.RegisterUser(req.Name, req.Email); err != nil {
		http.Error(w, "Failed to register", http.StatusInternalServerError)
		return
	}

	resp := Response{
		Message: "User registered successfully",
		UserID:  "1234",
	}

	// Encode response using json.NewEncoder
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

func (h *UserHandler) RegisterUserr(w http.ResponseWriter, r *http.Request) {
	// Read and decode manually
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusInternalServerError)
		return
	}

	var req RegisterUserRequest
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if err := h.service.RegisterUser(req.Name, req.Email); err != nil {
		http.Error(w, "Failed to register", http.StatusInternalServerError)
		return
	}

	resp := Response{
		Message: "User registered successfully",
		UserID:  "1234",
	}

	// Marshal manually and write
	jsonData, err := json.Marshal(resp)
	if err != nil {
		http.Error(w, "Failed to marshal response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(jsonData)
}
