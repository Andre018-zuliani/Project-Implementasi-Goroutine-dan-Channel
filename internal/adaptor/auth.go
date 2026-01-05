package adaptor

import (
	"encoding/json"
	"net/http"
	"session-23/internal/dto"
	"session-23/internal/usecase"
)

type AdaptorAuth struct {
	Usecase usecase.ServiceAuth
}

func NewAdaptorAuth(usecase *usecase.ServiceAuth) *AdaptorAuth {
	return &AdaptorAuth{Usecase: *usecase}
}

func (a *AdaptorAuth) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest

	// Decode request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(dto.LoginResponse{
			Success: false,
			Message: "Invalid request body",
		})
		return
	}

	// Process login
	response, err := a.Usecase.Login(r.Context(), req)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(dto.LoginResponse{
			Success: false,
			Message: "Internal server error",
		})
		return
	}

	// Send response
	w.Header().Set("Content-Type", "application/json")
	if response.Success {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusUnauthorized)
	}
	json.NewEncoder(w).Encode(response)
}
