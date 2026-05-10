package router

import (
	"net/http"
	"strings"
	"gym-helper/backend/internal/handler"
)

func New(muscleGroupHandler *handler.MuscleGroupHandler, exerciseHandler *handler.ExerciseHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/muscle-groups", muscleGroupHandler.HandleGetMuscleGroups)
	mux.HandleFunc("/api/exercises", func(w http.ResponseWriter, r *http.Request) {
		slug := strings.TrimPrefix(r.URL.Path, "/api/exercises/")
		if slug != "" && r.URL.Path != "/api/exercises" {
			exerciseHandler.HandleGetExerciseBySlug(w, r)
			return
		}
		exerciseHandler.HandleGetExercises(w, r)
	})

	return withCORS(mux)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
