package seeders

import (
	"diro-pilates-api/internal/models"
	"diro-pilates-api/pkg/database"
	"log"
)

func LoadSeeders() {
	var count int64

	database.DB.Model(&models.Court{}).Count(&count)

	if count == 0 {
		studios := []models.Court{
			{
				Name:        "Studio Reformer A",
				Description: "Ruangan Private",
				Slots: []models.CourtSlot{
					{StartTime: "09:00", EndTime: "10:00"},
					{StartTime: "10:00", EndTime: "11:00"},
					{StartTime: "11:00", EndTime: "12:00"},
				},
			},
			{
				Name:        "Studio Mat B",
				Description: "Ruangan Group",
				Slots: []models.CourtSlot{
					{StartTime: "13:00", EndTime: "14:00"},
					{StartTime: "14:00", EndTime: "15:00"},
				},
			},
		}

		result := database.DB.Create(&studios)
		if result.Error != nil {
			log.Fatal("failed to seed dummy data for Courts:", result.Error)
			return
		}

		log.Println("Dummy data for Courts has been successfully created!")
	}
}
