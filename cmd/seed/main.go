package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"

	"go-finance-htmx/internal/auth"
	"go-finance-htmx/internal/db"
	"go-finance-htmx/internal/domain"
	"go-finance-htmx/internal/repos/postgres"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://localhost:5432/finance?sslmode=disable"
	}
	database, err := db.Open(url)
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	defer database.Close()
	userRepo := postgres.NewUserRepo(database)
	catRepo := postgres.NewCategoryRepo(database)
	email := "api@example.com"
	password := "password"
	if e := os.Getenv("SEED_EMAIL"); e != "" {
		email = e
	}
	if p := os.Getenv("SEED_PASSWORD"); p != "" {
		password = p
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		log.Fatalf("hash password: %v", err)
	}
	ctx := context.Background()
	existing, _ := userRepo.GetByEmail(ctx, email)
	if existing != nil {
		log.Printf("user %s already exists", email)
	} else {
		u := &domain.User{
			ID:           uuid.New(),
			Email:        email,
			PasswordHash: hash,
			CreatedAt:    time.Now().UTC(),
		}
		if err := userRepo.Create(ctx, u); err != nil {
			log.Fatalf("create user: %v", err)
		}
		log.Printf("created user %s", email)
	}
	user, _ := userRepo.GetByEmail(ctx, email)
	if user == nil {
		log.Fatal("user not found after create")
	}
	list, _ := catRepo.ListByUser(ctx, user.ID, nil)
	if len(list) == 0 {
		c := &domain.Category{
			ID:         uuid.New(),
			UserID:     user.ID,
			Name:       "Food",
			Kind:       domain.KindExpense,
			IsArchived: false,
			CreatedAt:  time.Now().UTC(),
			UpdatedAt:  time.Now().UTC(),
		}
		if err := catRepo.Create(ctx, c); err != nil {
			log.Fatalf("create category: %v", err)
		}
		log.Printf("created category Food for user %s", email)
	} else {
		log.Printf("user already has categories")
	}
	fmt.Println("seed done")
}
