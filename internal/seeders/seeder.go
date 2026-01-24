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
				Description: "Ruangan private dengan peralatan reformer lengkap untuk sesi personal training",
				Slots: []models.CourtSlot{
					{StartTime: "07:00", EndTime: "08:00"},
					{StartTime: "08:00", EndTime: "09:00"},
					{StartTime: "09:00", EndTime: "10:00"},
					{StartTime: "10:00", EndTime: "11:00"},
					{StartTime: "11:00", EndTime: "12:00"},
					{StartTime: "13:00", EndTime: "14:00"},
					{StartTime: "14:00", EndTime: "15:00"},
					{StartTime: "15:00", EndTime: "16:00"},
				},
			},
			{
				Name:        "Studio Reformer B",
				Description: "Ruangan private premium dengan reformer terbaru dan pemandangan kota",
				Slots: []models.CourtSlot{
					{StartTime: "08:00", EndTime: "09:00"},
					{StartTime: "09:00", EndTime: "10:00"},
					{StartTime: "10:00", EndTime: "11:00"},
					{StartTime: "11:00", EndTime: "12:00"},
					{StartTime: "14:00", EndTime: "15:00"},
					{StartTime: "15:00", EndTime: "16:00"},
					{StartTime: "16:00", EndTime: "17:00"},
					{StartTime: "17:00", EndTime: "18:00"},
				},
			},
			{
				Name:        "Studio Mat A",
				Description: "Ruangan group class dengan kapasitas hingga 10 orang untuk kelas mat pilates",
				Slots: []models.CourtSlot{
					{StartTime: "06:00", EndTime: "07:00"},
					{StartTime: "07:00", EndTime: "08:00"},
					{StartTime: "09:00", EndTime: "10:00"},
					{StartTime: "10:00", EndTime: "11:00"},
					{StartTime: "16:00", EndTime: "17:00"},
					{StartTime: "17:00", EndTime: "18:00"},
					{StartTime: "18:00", EndTime: "19:00"},
					{StartTime: "19:00", EndTime: "20:00"},
				},
			},
			{
				Name:        "Studio Mat B",
				Description: "Ruangan group class nyaman dengan AC dan pencahayaan natural",
				Slots: []models.CourtSlot{
					{StartTime: "07:00", EndTime: "08:00"},
					{StartTime: "08:00", EndTime: "09:00"},
					{StartTime: "10:00", EndTime: "11:00"},
					{StartTime: "11:00", EndTime: "12:00"},
					{StartTime: "13:00", EndTime: "14:00"},
					{StartTime: "14:00", EndTime: "15:00"},
				},
			},
			{
				Name:        "Studio Cadillac",
				Description: "Ruangan eksklusif dengan peralatan cadillac untuk latihan rehabilitasi dan fleksibilitas",
				Slots: []models.CourtSlot{
					{StartTime: "09:00", EndTime: "10:00"},
					{StartTime: "10:00", EndTime: "11:00"},
					{StartTime: "11:00", EndTime: "12:00"},
					{StartTime: "14:00", EndTime: "15:00"},
					{StartTime: "15:00", EndTime: "16:00"},
				},
			},
			{
				Name:        "Studio Tower",
				Description: "Ruangan dengan tower unit untuk latihan kombinasi reformer dan tower",
				Slots: []models.CourtSlot{
					{StartTime: "08:00", EndTime: "09:00"},
					{StartTime: "09:00", EndTime: "10:00"},
					{StartTime: "13:00", EndTime: "14:00"},
					{StartTime: "14:00", EndTime: "15:00"},
					{StartTime: "16:00", EndTime: "17:00"},
					{StartTime: "17:00", EndTime: "18:00"},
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
