package models

type QRPayment struct {
	ID     int
	UserID int
	QRCode string
	Amount float64
}
