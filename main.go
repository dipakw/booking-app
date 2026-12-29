package main

import (
	"booking-app/core/db"
	"booking-app/core/payment"
	"booking-app/core/ticketing"
	"booking-app/pkg/http_api"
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
		os.Exit(1)
	}

	defer ticketing.Cleanup()

	// 4. Set up the payment service.
	paymentService, err := payment.New(&payment.Config{
		Processors: map[string]payment.Processor{
			"credit_card": payment.NewProcessorCreditCard(&payment.ProcessorInfo{
				Name:        "Credit card",
				Description: "Credit card payment simulation",
			}),
		},
	})
	if err != nil {
		log.Println("Failed to initiate the payment service:", err.Error())
		os.Exit(1)
	}

	// 3. Start the HTTP server.
	log.Println("Starting the HTTP server..")

	server := http_api.New(&http_api.Config{
		Net:            "tcp",
		DefaultPort:    "9191",
		DB:             database,
		Ticketing:      ticketing,
		PaymentService: paymentService,
	})

	if err := server.Start(); err != nil {
		log.Println("Failed to start the HTTP server:", err.Error())
		os.Exit(1)
	}

	log.Println("Server address:", server.Addr())

	server.Wait()
}
