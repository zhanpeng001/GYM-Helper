package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"gym-helper/backend/internal/repository"
)

type ExerciseHandler struct {
	repo *repository.ExerciseRepo
}

func NewExerciseHandler(repo *repository.ExerciseRepo) *ExerciseHandler {
	return &ExerciseHandler{repo: repo}
}

func (h *ExerciseHandler) HandleGetExercises(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	muscle := q.Get("muscle")
	equipment := q.Get("equipment")
	search := q.Get("search")
	difficulty := q.Get("difficulty")

	exercises, err := h.repo.GetExercises(muscle, equipment, search, difficulty)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to fetch exercises"})
		return
	}
	writeJSON(w, http.StatusOK, exercises)
}

func (h *ExerciseHandler) HandleGetExerciseBySlug(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/api/exercises/")
	if slug == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "slug is required"})
		return
	}

	exercise, err := h.repo.GetExerciseBySlug(slug)
	if err != nil {
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "exercise not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to fetch exercise"})
		return
	}
	writeJSON(w, http.StatusOK, exercise)
}
