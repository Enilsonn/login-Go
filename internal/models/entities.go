package models

import "time"

type User struct {
	ID               int64     `json:"id"`
	Email            string    `json:"email"`
	Password         string    `json:"password"`
	Status           bool      `json:"status"`
	RegistrationData time.Time `json:"registration_data"`
}

func NewUser(email, password string) *User {
	return &User{
		Email:            email,
		Password:         password,
		Status:           true,
		RegistrationData: time.Now(),
	}
}
