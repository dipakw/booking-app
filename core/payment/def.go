package payment

import "booking-app/core/db"

type PaymentStatus string

const (
	StatusCaptured PaymentStatus = "captured"
	StatusFailed   PaymentStatus = "failed"
)

type Config struct {
	DB         *db.DB
	Processors map[string]Processor
}

type ProcessorInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Result struct {
	Status     PaymentStatus
	Desciption string
}

type Processor interface {
	Info() *ProcessorInfo
	Process(amountUSDCents int64, data any) (*Result, error)
}

type PaymentService struct {
	cfg *Config
}
