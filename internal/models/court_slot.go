package models

import "time"

type CourtSlot struct {
	ID        int       `json:"id" gorm:"primaryKey"`
	StartTime string    `json:"start_time"`
	EndTime   string    `json:"end_time"`
	CourtID   int       `json:"court_id"`
	Court     Court     `json:"-" gorm:"foreignKey:CourtID"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
