package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"rest-api/internal/database"
	"rest-api/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func (h *Auth) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Некорректный JSON")
		return
	}

	user, err := h.store.GetUserByEmail(req.Email)
	if err != nil {
		if errors.Is(err, database.ErrUserNotFound) {
			respondError(w, http.StatusUnauthorized, "Неверный email или пароль")
			return
		}
		respondError(w, http.StatusInternalServerError, "Ошибка сервера")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		respondError(w, http.StatusUnauthorized, "Неверный email или пароль")
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
	})

	tokenString, err := token.SignedString(h.jwtSecret)

	if err != nil {
		respondError(w, http.StatusInternalServerError, "Ошибка генерациии токена")
		return
	}

	respondJSON(w, http.StatusOK, models.LoginResponse{
		Token: tokenString,
	})
}
