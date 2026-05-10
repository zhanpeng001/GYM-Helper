package model

type MuscleGroup struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Slug       string `json:"slug"`
	BodyMapZone string `json:"bodyMapZone"`
}
