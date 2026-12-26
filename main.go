package main

import (
	"booking-app/core/db"
	"booking-app/core/ticketing"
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

	database, err := db.New(&db.Config{
		DSN: dsn,
	})
	if err != nil {
		log.Println("Failed to connect to the database:", err.Error())
		os.Exit(1)
	}

	defer database.Cleanup()

	// 2. Initiate the ticketing system.
	log.Println("Initiating the ticketing core system..")

	ticketing, err := ticketing.New(&ticketing.Config{
		DB: database,
	})
	if err != nil {
		log.Println("Failed to initiate the ticketing core system:", err.Error())
	}

	defer ticketing.Cleanup()

	log.Println("We are good so far.")
}
