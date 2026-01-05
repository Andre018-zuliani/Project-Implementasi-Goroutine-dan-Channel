package wire

import (
	"session-23/internal/adaptor"
	"session-23/internal/data/repository"
	"session-23/internal/middleware"
	"session-23/internal/usecase"

	"github.com/go-chi/chi/v5"
)

func Wiring(repo repository.Repository) *chi.Mux {
	router := chi.NewRouter()
	
	// Apply middleware untuk logging durasi eksekusi
	router.Use(middleware.Logger)
	
	// Wire routes
	wireAuth(router, repo)
	wireCar(router, repo)
	
	return router
}

func wireAuth(router *chi.Mux, repo repository.Repository) {
	useCaseAuth := usecase.NewServiceAuth(&repo)
	adaptorAuth := adaptor.NewAdaptorAuth(useCaseAuth)
	router.Post("/login", adaptorAuth.Login)
}

func wireCar(router *chi.Mux, repo repository.Repository) {
	useCaseCar := usecase.NewServiceCar(&repo)
	adaptorCar := adaptor.NewAdaptorCar(useCaseCar)
	router.Get("/dashboard", adaptorCar.Dashboard)
}
