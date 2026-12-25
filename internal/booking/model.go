package booking

import "errors"

type Court struct {
	ID int `json:"id"`
	Name string `json:"name"`
}

type Booking struct {
	ID int `json:"id"`
	CourtID int `json:"court_id"`
	CustomerName string `json:"customer_name"`
	BookingDate string `json:"booking_date"`
	StartHour int `json:"start_hour"`
}

var (
	ErrInvalid = errors.New("data tidak valid")
	ErrNotFound = errors.New("data tidak ditemukan")
	ErrSlotTaken = errors.New("slot sudah diambil")
)
