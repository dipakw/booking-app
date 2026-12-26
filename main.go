package main

import (
	"booking-app/core/db"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Failed to load the .env file")
		os.Exit(1)
	}
}

func main() {
	// 1. Connect to the database.
	log.Println("Conneting to the database..")

	if os.Getenv("DB_TYPE") != "postgres" {
		log.Println("Only the postgres database type is supported")
		os.Exit(1)
	}

	// [attention]: we could add db connection info validation to show more useful and custom error messages.
	dsn := fmt.Sprintf(
		"%s://%s:%s@%s:%s/%s",
		os.Getenv("DB_TYPE"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASS"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	_, err := db.New(&db.Config{
		DSN: dsn,
	})
	if err != nil {
		log.Println("Failed to connect to the database:", err.Error())
		os.Exit(1)
	}

	log.Println("we are good to go!")
}
