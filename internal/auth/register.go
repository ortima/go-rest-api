package auth

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"rest-api/internal/database"
	"rest-api/internal/models"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func (h *Auth) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Некорректный JSON")
		return
	}

	req.Email = strings.TrimSpace(req.Email)
	req.Password = strings.TrimSpace(req.Password)

	if req.Email == "" || req.Password == "" {
		respondError(w, http.StatusBadRequest, "Пароль или email пустой")
		return
	}

	_, err := h.store.GetUserByEmail(req.Email)

	if err == nil {
		respondError(w, http.StatusBadRequest, "Пользователь с таким email уже существует")
		return
	}

	if err != nil && !errors.Is(err, database.ErrUserNotFound) {
		// реальная ошибка БД
		log.Printf("GetUserByEmail error: %v", err)
		respondError(w, http.StatusInternalServerError, "Ошибка сервера")
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	user, err := h.store.Create(req.Email, string(hashedPassword))

	if err != nil {
		log.Printf("Register error: %v", err)
		respondError(w, http.StatusInternalServerError, "Ошибка создания пользователя")
		return
	}

	response := models.RegisterResponse{
		ID:    user.ID,
		Email: user.Email,
	}

	respondJSON(w, http.StatusCreated, response)
}
