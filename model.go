package main

import (
	"time"

	"github.com/IOU4/chirpy/internal/database"
	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

type LoggedUser struct {
	User
	Token					string	`json:"token"`
	RefreshToken	string	`json:"refresh_token"`
}

func MapDbUserToUser(user database.User) User {
	return User{
		ID: user.ID,
		Email: user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	Body      string		`json:"body"`
	UserID    uuid.UUID `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func MapDbChirpToChirp(chirp database.Chirp) Chirp {
	return Chirp{
		ID:	chirp.ID,
		Body: chirp.Body,
		UserID: chirp.UserID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
	}
}
