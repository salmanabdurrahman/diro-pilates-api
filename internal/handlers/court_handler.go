package handlers

import (
	"diro-pilates-api/internal/models"
	"diro-pilates-api/pkg/database"
	"diro-pilates-api/pkg/utils"
	"net/http"
)

// GetCourts handles the HTTP request to fetch all courts from the database.
func GetCourts(w http.ResponseWriter, r *http.Request) {
	var courts []models.Court

	if result := database.DB.Preload("Slots").Find(&courts); result.Error != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, "Failed to fetch Courts data")
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "Fetched Courts data successfully", courts)
}
