package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"gym-helper/backend/internal/handler"
	"gym-helper/backend/internal/repository"
	"gym-helper/backend/internal/router"
)

func main() {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		dsn = "root:password@tcp(localhost:3306)/gym_helper?parseTime=true"
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	repo := repository.NewExerciseRepo(db)
	muscleGroupHandler := handler.NewMuscleGroupHandler(repo)
	exerciseHandler := handler.NewExerciseHandler(repo)
	r := router.New(muscleGroupHandler, exerciseHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server running on :%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
