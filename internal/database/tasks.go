package database

import (
	"database/sql"
	"errors"
	"rest-api/internal/models"
	"time"

	"github.com/jmoiron/sqlx"
)

type TaskStore struct {
	db *sqlx.DB
}

func NewTaskStore(db *sqlx.DB) *TaskStore {
	return &TaskStore{db: db}
}

func (s *TaskStore) GetAll() ([]models.Task, error) {
	var tasks []models.Task

	query := `
	SELECT id, title, description,completed, created_at, updated_at
	FROM tasks order by created_at desc;
	`

	err := s.db.Select(&tasks, query)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

var ErrTaskNotFound = errors.New("task not found")

func (s *TaskStore) GetById(id int) (*models.Task, error) {
	var task models.Task

	query := `
	SELECT id, title, description, completed, created_at, updated_at
	FROM tasks
	WHERE id = $1
	`

	err := s.db.Get(&task, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	return &task, nil
}

func (s *TaskStore) CreateTask(input models.CreateTaskInput) (*models.Task, error) {
	var task models.Task

	query := `
	INSERT INTO tasks(title, description, completed, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id, title, description, completed, created_at, updated_at;
	`

	now := time.Now()

	err := s.db.QueryRowx(query, input.Title, input.Description, input.Completed, now, now).StructScan(&task)

	if err != nil {
		return nil, err
	}

	return &task, nil
}

func (s *TaskStore) UpdateTask(id int, input models.UpdateTaskInput) (*models.Task, error) {
	query := `
	UPDATE tasks
	SET
		title = COALESCE($1, title),
		description = COALESCE($2, description),
		completed = COALESCE($3, completed),
		updated_at = $4
	WHERE id = $5
	RETURNING id, title, description, completed, created_at, updated_at;
	`

	var task models.Task
	now := time.Now()

	err := s.db.QueryRowx(
		query,
		input.Title,
		input.Description,
		input.Completed,
		now,
		id,
	).StructScan(&task)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	return &task, nil
}

func (s *TaskStore) DeleteTaskById(id int) error {
	query := `DELETE FROM tasks WHERE id =$1`

	result, err := s.db.Exec(query, id)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrTaskNotFound
	}

	return nil
}
