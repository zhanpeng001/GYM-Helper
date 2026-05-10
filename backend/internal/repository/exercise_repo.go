package repository

import (
	"database/sql"
	"gym-helper/backend/internal/model"
)

type ExerciseRepo struct {
	db *sql.DB
}

func NewExerciseRepo(db *sql.DB) *ExerciseRepo {
	return &ExerciseRepo{db: db}
}

func (r *ExerciseRepo) GetMuscleGroups() ([]model.MuscleGroup, error) {
	rows, err := r.db.Query("SELECT id, name, slug, body_map_zone FROM muscle_groups ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []model.MuscleGroup
	for rows.Next() {
		var g model.MuscleGroup
		if err := rows.Scan(&g.ID, &g.Name, &g.Slug, &g.BodyMapZone); err != nil {
			return nil, err
		}
		groups = append(groups, g)
	}
	return groups, rows.Err()
}

func (r *ExerciseRepo) GetExercises(muscle, equipment, search, difficulty string) ([]model.Exercise, error) {
	query := `
		SELECT e.id, e.name, e.slug, e.muscle_group_id, mg.name, e.equipment, e.type, e.difficulty, e.gif_url
		FROM exercises e
		JOIN muscle_groups mg ON e.muscle_group_id = mg.id
		WHERE 1=1
	`
	var args []interface{}

	if muscle != "" {
		query += " AND mg.slug = ?"
		args = append(args, muscle)
	}
	if equipment != "" {
		query += " AND e.equipment = ?"
		args = append(args, equipment)
	}
	if difficulty != "" {
		query += " AND e.difficulty = ?"
		args = append(args, difficulty)
	}
	if search != "" {
		query += " AND (e.name LIKE ? OR mg.name LIKE ? OR e.equipment LIKE ?)"
		s := "%" + search + "%"
		args = append(args, s, s, s)
	}

	query += " ORDER BY e.name"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exercises []model.Exercise
	for rows.Next() {
		var e model.Exercise
		if err := rows.Scan(&e.ID, &e.Name, &e.Slug, &e.MuscleGroupID, &e.MuscleGroupName, &e.Equipment, &e.Type, &e.Difficulty, &e.GifURL); err != nil {
			return nil, err
		}
		exercises = append(exercises, e)
	}
	return exercises, rows.Err()
}

func (r *ExerciseRepo) GetExerciseBySlug(slug string) (*model.Exercise, error) {
	query := `
		SELECT e.id, e.name, e.slug, e.muscle_group_id, mg.name, e.equipment, e.type, e.difficulty, e.gif_url, e.instructions, e.tips
		FROM exercises e
		JOIN muscle_groups mg ON e.muscle_group_id = mg.id
		WHERE e.slug = ?
	`

	var e model.Exercise
	var instructionsJSON string
	err := r.db.QueryRow(query, slug).Scan(
		&e.ID, &e.Name, &e.Slug, &e.MuscleGroupID, &e.MuscleGroupName,
		&e.Equipment, &e.Type, &e.Difficulty, &e.GifURL,
		&instructionsJSON, &e.Tips,
	)
	if err != nil {
		return nil, err
	}

	e.Instructions = parseInstructions(instructionsJSON)
	return &e, nil
}

func parseInstructions(json string) []string {
	// Instructions are stored as JSON array string in the DB
	// Simple parser: strip brackets and quotes, split by comma
	if len(json) < 2 {
		return nil
	}
	inner := json[1 : len(json)-1]
	var steps []string
	for _, s := range splitJSONArray(inner) {
		step := trimQuotes(s)
		steps = append(steps, step)
	}
	return steps
}

func splitJSONArray(s string) []string {
	var parts []string
	inQuote := false
	escaped := false
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if escaped {
			escaped = false
			continue
		}
		if c == '\\' {
			escaped = true
			continue
		}
		if c == '"' {
			inQuote = !inQuote
		}
		if c == ',' && !inQuote {
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	parts = append(parts, s[start:])
	return parts
}

func trimQuotes(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}
