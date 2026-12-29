package http_api

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

func New(cfg *Config) *HttpAPI {
	if cfg.Net == "" {
		cfg.Net = "tcp"
	}

	if cfg.Addr == "" {
		cfg.Addr = ":" + cfg.DefaultPort
	}

	mux := http.NewServeMux()

	ctx, cancel := context.WithCancel(context.Background())

	ha := &HttpAPI{
		cfg:    cfg,
		ctx:    ctx,
		cancel: cancel,
		server: &http.Server{
			Addr:              cfg.Addr,
			Handler:           cors(mux),
			ReadHeaderTimeout: 5 * time.Second,
		},
	}

	// Resgister endpoints.
	mux.HandleFunc("GET /api/v1/events", ha.authenticate(ha.endpointListEvents))
	mux.HandleFunc("GET /api/v1/events/{event_id}/tickets/tier/{tier_id}", ha.authenticate(ha.endpointTicketDetail))
	mux.HandleFunc("POST /api/v1/events/{event_id}/tickets/tier/{tier_id}/book", ha.authenticate(ha.endpointBookEventTierTicket))
	mux.HandleFunc("GET /api/v1/events/bookings", ha.authenticate(ha.endpointListBookings))
	mux.HandleFunc("POST /api/v1/events/bookings/{id}/payment", ha.authenticate(ha.endpointPayment))
	mux.HandleFunc("GET /api/v1/users", ha.endpointListUsers)
	mux.HandleFunc("GET /api/v1/users/me", ha.authenticate(ha.endpointUserMe))

	// Catch all unresolved paths.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		ha.responseNotFound(w, "")
	})

	return ha
}

func (ha *HttpAPI) Start() error {
	listener, err := net.Listen(ha.cfg.Net, ha.cfg.Addr)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	ha.listener = listener

	go func() {
		if err := ha.server.Serve(listener); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			ha.cancel()
		}
	}()

	return nil
}

func (ha *HttpAPI) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := ha.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("failed to shutdown http server: %w", err)
	}

	return nil
}

func (ha *HttpAPI) Addr() string {
	if ha.listener == nil {
		return ""
	}

	addr := ha.listener.Addr().String()
	addr = strings.Replace(addr, "[::]", "localhost", 1)

	return "http://" + addr
}

func (ha *HttpAPI) Wait() {
	<-ha.ctx.Done()
}
