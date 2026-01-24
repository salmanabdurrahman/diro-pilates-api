package models

import "time"

type Reservation struct {
	ID        int       `json:"id" gorm:"primaryKey"`
	Date      string    `json:"date"`
	Timeslot  string    `json:"timeslot"`
	UserID    string    `json:"user_id"`
	CourtID   int       `json:"court_id"`
	Court     Court     `json:"-" gorm:"foreignKey:CourtID"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
