package main

import (
	"context"
	"encoding/gob"
	"fmt"
	"os"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/mauricio-msp/banking-api/internal/services"
	"github.com/mauricio-msp/banking-api/internal/web/server"
)

func init() {
	gob.Register(uuid.UUID{})
}

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("error loading .env file")
		return
	}

	ctx := context.Background()
	pool, err := pgxpool.New(
		ctx,
		fmt.Sprintf(
			"user=%s password=%s host=%s port=%s dbname=%s",
			os.Getenv("BANKING_DATABASE_USER"),
			os.Getenv("BANKING_DATABASE_PASSWORD"),
			os.Getenv("BANKING_DATABASE_HOST"),
			os.Getenv("BANKING_DATABASE_PORT"),
			os.Getenv("BANKING_DATABASE_NAME"),
		),
	)

	if err != nil {
		fmt.Printf("error connecting to database: %v\n", err)
		os.Exit(1)
	}

	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		fmt.Printf("failed to ping database: %v\n", err)
		os.Exit(1)
	}

	accountService := services.NewAccountService(pool)

	srv := server.NewServer(accountService)
	srv.BindRoutes()

	if err := srv.Start(); err != nil {
		fmt.Printf("failed to start server: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Server is running on port 8080")
}
