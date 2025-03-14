package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/google/uuid"

	"go-finance-htmx/internal/auth"
	"go-finance-htmx/internal/db"
	"go-finance-htmx/internal/domain"
	"go-finance-htmx/internal/repos"
	"go-finance-htmx/internal/repos/postgres"
)

const defaultPassword = "password"

var expenseCategories = []string{"Food", "Transport", "Shopping", "Bills", "Entertainment", "Health", "Subscriptions"}
var incomeCategories = []string{"Salary", "Freelance", "Investments", "Other income"}
var merchants = []string{"Supermarket", "Gas station", "Amazon", "Netflix", "Spotify", "Electric Co", "Water Co", "Pharmacy", "Coffee shop", "Restaurant", "Uber", "Cinema", "Gym", "Bookstore", "Office Depot"}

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
	txRepo := postgres.NewTransactionRepo(database)
	password := defaultPassword
	if p := os.Getenv("SEED_PASSWORD"); p != "" {
		password = p
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		log.Fatalf("hash password: %v", err)
	}
	ctx := context.Background()
	users := []string{"api@example.com", "demo@example.com"}
	if e := os.Getenv("SEED_EMAIL"); e != "" {
		users = []string{e}
	}
	for _, email := range users {
		seedUser(ctx, userRepo, catRepo, txRepo, email, hash)
	}
	fmt.Println("seed done")
}

func seedUser(ctx context.Context, userRepo *postgres.UserRepo, catRepo *postgres.CategoryRepo, txRepo *postgres.TransactionRepo, email, passwordHash string) {
	existing, _ := userRepo.GetByEmail(ctx, email)
	var user *domain.User
	if existing != nil {
		user = existing
		log.Printf("user %s already exists, seeding categories/transactions if missing", email)
	} else {
		user = &domain.User{
			ID:           uuid.New(),
			Email:        email,
			PasswordHash: passwordHash,
			CreatedAt:    time.Now().UTC(),
		}
		if err := userRepo.Create(ctx, user); err != nil {
			log.Fatalf("create user %s: %v", email, err)
		}
		log.Printf("created user %s", email)
	}
	categories, _ := catRepo.ListByUser(ctx, user.ID, nil)
	catByKind := make(map[domain.Kind][]*domain.Category)
	for _, c := range categories {
		catByKind[c.Kind] = append(catByKind[c.Kind], c)
	}
	if len(categories) == 0 {
		now := time.Now().UTC()
		for _, name := range expenseCategories {
			c := &domain.Category{
				ID:         uuid.New(),
				UserID:     user.ID,
				Name:       name,
				Kind:       domain.KindExpense,
				IsArchived: false,
				CreatedAt:  now,
				UpdatedAt:  now,
			}
			if err := catRepo.Create(ctx, c); err != nil {
				log.Fatalf("create category: %v", err)
			}
			catByKind[domain.KindExpense] = append(catByKind[domain.KindExpense], c)
		}
		for _, name := range incomeCategories {
			c := &domain.Category{
				ID:         uuid.New(),
				UserID:     user.ID,
				Name:       name,
				Kind:       domain.KindIncome,
				IsArchived: false,
				CreatedAt:  now,
				UpdatedAt:  now,
			}
			if err := catRepo.Create(ctx, c); err != nil {
				log.Fatalf("create category: %v", err)
			}
			catByKind[domain.KindIncome] = append(catByKind[domain.KindIncome], c)
		}
		log.Printf("created %d expense + %d income categories for %s", len(expenseCategories), len(incomeCategories), email)
	}
	categories, _ = catRepo.ListByUser(ctx, user.ID, nil)
	expenseCats := catByKind[domain.KindExpense]
	if len(expenseCats) == 0 {
		for _, c := range categories {
			if c.Kind == domain.KindExpense {
				expenseCats = append(expenseCats, c)
			}
		}
	}
	incomeCats := catByKind[domain.KindIncome]
	if len(incomeCats) == 0 {
		for _, c := range categories {
			if c.Kind == domain.KindIncome {
				incomeCats = append(incomeCats, c)
			}
		}
	}
	filter := repos.TransactionFilter{Limit: 1}
	existingTx, _ := txRepo.List(ctx, user.ID, filter)
	if len(existingTx) > 0 {
		log.Printf("user %s already has transactions, skipping", email)
		return
	}
	now := time.Now().UTC()
	expenseAmounts := []int64{499, 1299, 2499, 4299, 899, 1599, 3299, 1099, 599, 1899}
	incomeAmounts := []int64{350000, 120000, 25000, 5000, 15000}
	rng := rand.New(rand.NewSource(0))
	var txCount int
	for monthAgo := 0; monthAgo <= 3; monthAgo++ {
		base := now.AddDate(0, -monthAgo, 0)
		if len(incomeCats) > 0 {
			day := 1 + rng.Intn(5)
			occ := time.Date(base.Year(), base.Month(), day, 9, 0, 0, 0, time.UTC)
			amount := incomeAmounts[rng.Intn(len(incomeAmounts))]
			if monthAgo == 0 {
				amount = 350000
			}
			cat := incomeCats[rng.Intn(len(incomeCats))]
			tx := &domain.Transaction{
				ID:          uuid.New(),
				UserID:      user.ID,
				OccurredOn:  occ,
				Kind:        domain.KindIncome,
				AmountCents: amount,
				Currency:    "USD",
				CategoryID:  cat.ID,
				Merchant:    "Employer",
				Note:        "Monthly salary",
				CreatedAt:   now,
				UpdatedAt:   now,
			}
			if err := txRepo.Create(ctx, tx); err != nil {
				log.Fatalf("create transaction: %v", err)
			}
			txCount++
			if monthAgo <= 1 && rng.Intn(2) == 0 && len(incomeCats) > 1 {
				day2 := 10 + rng.Intn(15)
				occ2 := time.Date(base.Year(), base.Month(), day2, 14, 0, 0, 0, time.UTC)
				tx2 := &domain.Transaction{
					ID:          uuid.New(),
					UserID:      user.ID,
					OccurredOn:  occ2,
					Kind:        domain.KindIncome,
					AmountCents: 15000 + int64(rng.Intn(20000)),
					Currency:    "USD",
					CategoryID:  incomeCats[rng.Intn(len(incomeCats))].ID,
					Merchant:    "Client",
					Note:        "Freelance",
					CreatedAt:   now,
					UpdatedAt:   now,
				}
				if err := txRepo.Create(ctx, tx2); err != nil {
					log.Fatalf("create transaction: %v", err)
				}
				txCount++
			}
		}
		nExpense := 8 + rng.Intn(12)
		for i := 0; i < nExpense; i++ {
			if len(expenseCats) == 0 {
				break
			}
			day := 1 + rng.Intn(28)
			if day > 28 {
				day = 28
			}
			occ := time.Date(base.Year(), base.Month(), day, 10+rng.Intn(8), rng.Intn(60), 0, 0, time.UTC)
			amount := expenseAmounts[rng.Intn(len(expenseAmounts))]
			cat := expenseCats[rng.Intn(len(expenseCats))]
			merchant := merchants[rng.Intn(len(merchants))]
			tx := &domain.Transaction{
				ID:          uuid.New(),
				UserID:      user.ID,
				OccurredOn:  occ,
				Kind:        domain.KindExpense,
				AmountCents: amount,
				Currency:    "USD",
				CategoryID:  cat.ID,
				Merchant:    merchant,
				Note:        "",
				CreatedAt:   now,
				UpdatedAt:   now,
			}
			if err := txRepo.Create(ctx, tx); err != nil {
				log.Fatalf("create transaction: %v", err)
			}
			txCount++
		}
	}
	log.Printf("created %d transactions for %s", txCount, email)
}
