package http_api

import (
	"booking-app/core/db"
	"booking-app/core/payment"
	"booking-app/core/ticketing"
	"context"
	"net"
	"net/http"
)

type Config struct {
	Net            string // tcp, tcp4, tcp6
	Addr           string // e.g. :8080
	DefaultPort    string
	DB             *db.DB
	Ticketing      *ticketing.Ticketing
	PaymentService *payment.PaymentService
}

type HttpAPI struct {
	cfg      *Config
	server   *http.Server
	listener net.Listener
	ctx      context.Context
	cancel   context.CancelFunc
}

type User struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}
