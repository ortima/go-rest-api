package database

import (
	"database/sql"
	"errors"
	"log"
	"rest-api/internal/models"

	"github.com/jmoiron/sqlx"
)

var ErrUserNotFound = errors.New("user not found")

type UserStore struct {
	db *sqlx.DB
}

func NewUserStore(db *sqlx.DB) *UserStore {
	return &UserStore{db: db}
}

func (s *UserStore) Create(email, passwordHash string) (*models.User, error) {
	query := `INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id, email, password_hash, created_at, updated_at`

	var user models.User

	err := s.db.QueryRowx(query, email, passwordHash).StructScan(&user)

	if err != nil {
		log.Printf("Create user error: %v", err)
		return nil, err
	}

	return &user, nil
}

func (s *UserStore) GetUserByEmail(email string) (*models.User, error) {
	query := "SELECT id, email, password_hash, created_at, updated_at FROM users WHERE email = $1"

	var user models.User

	err := s.db.QueryRowx(query, email).StructScan(&user)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}
