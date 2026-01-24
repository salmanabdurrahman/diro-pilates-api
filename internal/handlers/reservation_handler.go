package handlers

import (
	"diro-pilates-api/internal/models"
	"diro-pilates-api/pkg/database"
	"diro-pilates-api/pkg/utils"
	"encoding/json"
	"net/http"
)

type SlotStatus struct {
	Time     string `json:"time"`
	IsBooked bool   `json:"is_booked"`
}

// CreateReservation handles the HTTP request to create a new reservation.
func CreateReservation(w http.ResponseWriter, r *http.Request) {
	var input models.Reservation
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	// Validate required fields
	if input.Date == "" || input.Timeslot == "" || input.UserID == "" || input.CourtID == 0 {
		utils.ErrorResponse(w, http.StatusBadRequest, "All fields are required: date, timeslot, user_id, court_id")
		return
	}

	var existingBooking models.Reservation
	result := database.DB.Where("court_id = ? AND date = ? AND timeslot = ?", input.CourtID, input.Date, input.Timeslot).First(&existingBooking)

	if result.RowsAffected > 0 {
		utils.ErrorResponse(w, http.StatusConflict, "Sorry, this time slot is already fully booked!")
		return
	}

	var validSlot int64
	database.DB.Model(&models.CourtSlot{}).
		Where("court_id = ? AND start_time = ?", input.CourtID, input.Timeslot).
		Count(&validSlot)

	if validSlot == 0 {
		utils.ErrorResponse(w, http.StatusBadRequest, "Operating hours are not valid for this court")
		return
	}

	if err := database.DB.Create(&input).Error; err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, "Failed to save the reservation")
		return
	}

	utils.SuccessResponse(w, http.StatusCreated, "Reservation was successfully created.", input)
}

// CheckAvailability handles the HTTP request to check court slot availability for a given date and court ID.
func CheckAvailability(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	courtID := r.URL.Query().Get("court_id")

	if date == "" || courtID == "" {
		utils.ErrorResponse(w, http.StatusBadRequest, "Parameters date and court_id are required")
		return
	}

	var slots []models.CourtSlot
	if err := database.DB.Where("court_id = ?", courtID).Find(&slots).Error; err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, "Court not found")
		return
	}

	var bookedTimes []string

	database.DB.Model(&models.Reservation{}).
		Where("date = ? AND court_id = ?", date, courtID).
		Pluck("timeslot", &bookedTimes)

	bookedMap := make(map[string]bool)
	for _, t := range bookedTimes {
		bookedMap[t] = true
	}

	var response []SlotStatus
	for _, slot := range slots {
		isBooked := bookedMap[slot.StartTime]

		response = append(response, SlotStatus{
			Time:     slot.StartTime,
			IsBooked: isBooked,
		})
	}

	utils.SuccessResponse(w, http.StatusOK, "Fetched Booked Court data successfully", map[string]any{
		"court_id": courtID,
		"date":     date,
		"slots":    response,
	})
}
