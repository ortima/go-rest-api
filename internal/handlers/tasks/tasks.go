package tasks

import (
	"encoding/json"
	"errors"
	"net/http"
	"rest-api/internal/database"
	"rest-api/internal/models"
	"rest-api/internal/utils"
	"strconv"
	"strings"
)

type TaskHandler struct {
	store *database.TaskStore
}

var (
	respondJSON  = utils.RespondJSON
	respondError = utils.RespondError
)

func NewHandlers(store *database.TaskStore) *TaskHandler {
	return &TaskHandler{
		store: store,
	}
}

func (h *TaskHandler) GetAllTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.store.GetAll()

	if err != nil {
		respondError(w, http.StatusInternalServerError, "Ошибка получения задач")
		return
	}

	respondJSON(w, http.StatusOK, tasks)
}

func (h *TaskHandler) GetTaskById(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, "/tasks/") {
		http.NotFound(w, r)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/tasks/")
	parts := strings.Split(path, "/")

	if len(parts) != 1 || parts[0] == "" {
		respondError(w, http.StatusBadRequest, "Некорректный ID задачи")
		return
	}

	id, err := strconv.Atoi(parts[0])
	if err != nil {
		respondError(w, http.StatusBadRequest, "ID должен быть числом")
		return
	}

	task, err := h.store.GetById(id)
	if err != nil {
		if errors.Is(err, database.ErrTaskNotFound) {
			respondError(w, http.StatusNotFound, "Задача не найдена")
			return
		}

		respondError(w, http.StatusInternalServerError, "Внутренняя ошибка")
		return
	}

	respondJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var input models.CreateTaskInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Неккореткные данные отправлены")
		return
	}

	if strings.TrimSpace(input.Title) == "" {
		respondError(w, http.StatusBadRequest, "Заголовок должен быть")
		return
	}

	task, err := h.store.CreateTask(input)

	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, task)
}

func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, "/tasks/") {
		http.NotFound(w, r)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "ID должен быть числом")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var input models.UpdateTaskInput

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Некорректный JSON")
		return
	}

	if input.Title != nil && strings.TrimSpace(*input.Title) == "" {
		respondError(w, http.StatusBadRequest, "Заголовок обязателен")
		return
	}

	if input.Title == nil && input.Description == nil && input.Completed == nil {
		respondError(w, http.StatusBadRequest, "Нет данных для обновления")
		return
	}

	task, err := h.store.UpdateTask(id, input)
	if err != nil {
		if errors.Is(err, database.ErrTaskNotFound) {
			respondError(w, http.StatusNotFound, "Задача не найдена")
			return
		}
		respondError(w, http.StatusInternalServerError, "Ошибка обновления задачи")
		return
	}

	respondJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, "/tasks/") {
		http.NotFound(w, r)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/tasks/")
	parts := strings.Split(path, "/")

	id, err := strconv.Atoi(parts[0])
	if err != nil {
		respondError(w, http.StatusBadRequest, "ID должен быть числом")
		return
	}

	err = h.store.DeleteTaskById(id)

	if err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}

	respondJSON(w, http.StatusNoContent, nil)
}
