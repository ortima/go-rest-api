package auth

import (
	"rest-api/internal/database"
	"rest-api/internal/utils"
)

type Auth struct {
	store     *database.UserStore
	jwtSecret []byte
}

func NewAuthHandler(store *database.UserStore, jwtSecret []byte) *Auth {
	return &Auth{
		store:     store,
		jwtSecret: jwtSecret,
	}
}

var (
	respondJSON  = utils.RespondJSON
	respondError = utils.RespondError
)
