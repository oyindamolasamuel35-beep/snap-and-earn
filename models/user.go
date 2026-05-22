package models

type User struct {
	ID       string
	Username string
	Email    string
	Password string

	Wallet float64
}
