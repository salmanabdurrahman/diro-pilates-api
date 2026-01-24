package routes

import (
	"diro-pilates-api/internal/handlers"
	"diro-pilates-api/pkg/utils"
	"net/http"
)

func InitAPIRoutes() {
	// /api/reservations
	http.HandleFunc("/api/reservations", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handlers.CreateReservation(w, r)
		default:
			utils.ErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	})

	// /api/reservations/check
	http.HandleFunc("/api/reservations/check", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.CheckAvailability(w, r)
		default:
			utils.ErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	})

	// /api/courts
	http.HandleFunc("/api/courts", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.GetCourts(w, r)
		default:
			utils.ErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	})
}
