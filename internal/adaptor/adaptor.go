package adaptor

import (
	"encoding/json"
	"net/http"
	"session-23/internal/usecase"
	"strconv"
)

type AdaptorCar struct {
	Usecase usecase.ServiceCar
}

func NewAdaptorCar(usecase *usecase.ServiceCar) *AdaptorCar {
	return &AdaptorCar{Usecase: *usecase}
}

func (usecaseAdaptor *AdaptorCar) Dashboard(w http.ResponseWriter, r *http.Request) {
	// Get query parameter untuk limit (default 10)
	limitStr := r.URL.Query().Get("limit")
	limit := 10
	if limitStr != "" {
		if val, err := strconv.Atoi(limitStr); err == nil && val > 0 {
			limit = val
		}
	}

	// Get query parameter untuk tipe eksekusi (serial atau concurrent)
	execType := r.URL.Query().Get("type")
	if execType == "" {
		execType = "concurrent"
	}

	var response interface{}
	var err error

	// Execute berdasarkan tipe
	if execType == "serial" {
		response, err = usecaseAdaptor.Usecase.DashboardSerial(r.Context(), limit)
	} else {
		response, err = usecaseAdaptor.Usecase.DashboardConcurrent(r.Context(), limit)
	}

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":   err.Error(),
			"message": "Failed to fetch dashboard data",
		})
		return
	}

	// Send success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    response,
		"type":    execType,
	})
}
