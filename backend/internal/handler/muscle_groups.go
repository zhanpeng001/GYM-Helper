package handler

import (
	"encoding/json"
	"net/http"
	"gym-helper/backend/internal/repository"
)

type MuscleGroupHandler struct {
	repo *repository.ExerciseRepo
}

func NewMuscleGroupHandler(repo *repository.ExerciseRepo) *MuscleGroupHandler {
	return &MuscleGroupHandler{repo: repo}
}

func (h *MuscleGroupHandler) HandleGetMuscleGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := h.repo.GetMuscleGroups()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to fetch muscle groups"})
		return
	}
	writeJSON(w, http.StatusOK, groups)
}
