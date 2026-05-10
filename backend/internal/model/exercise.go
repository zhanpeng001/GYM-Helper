package model

type Exercise struct {
	ID              int      `json:"id"`
	Name            string   `json:"name"`
	Slug            string   `json:"slug"`
	MuscleGroupID   int      `json:"muscleGroupId"`
	MuscleGroupName string   `json:"muscleGroupName"`
	Equipment       string   `json:"equipment"`
	Type            string   `json:"type"`
	Difficulty      string   `json:"difficulty"`
	GifURL          string   `json:"gifUrl"`
	Instructions    []string `json:"instructions"`
	Tips            *string  `json:"tips"`
}
