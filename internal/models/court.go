package models

import "time"

type Court struct {
	ID           int           `json:"id" gorm:"primaryKey"`
	Name         string        `json:"name" gorm:"type:varchar(100);not null"`
	Description  string        `json:"description" gorm:"type:text"`
	Slots        []CourtSlot   `json:"slots,omitempty"`
	Reservations []Reservation `json:"reservations,omitempty"`
	CreatedAt    time.Time     `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time     `json:"updated_at" gorm:"autoUpdateTime"`
}
