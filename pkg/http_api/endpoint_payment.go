package http_api

import (
	"booking-app/core/payment"
	"booking-app/core/ticketing"
	"booking-app/core/utils"
	"context"
	"encoding/json"
	"net/http"
)

type paymentPayload struct {
	Processor string          `json:"processor"`
	Info      json.RawMessage `json:"info"`
}

func (ha *HttpAPI) endpointPayment(w http.ResponseWriter, r *http.Request) {
	// Get the authenticated user.
	user := ha.getAuthenticatedUser(r)

	// Get the booking ID to pay for.
	// Assuming max 1 million bookings to save db hammering.
	id := utils.ParseInt64(r.PathValue("id"), 0, 1, 10000000)

	if id == 0 {
		ha.responseNotFound(w, "")
		return
	}

	var payload paymentPayload

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		ha.responseJson(w, http.StatusBadRequest, &KV{
			"error": "invalid request payload",
		})
		return
	}

	if payload.Processor == "" || !ha.cfg.PaymentService.HasProcessor(payload.Processor) {
		ha.responseJson(w, http.StatusBadRequest, &KV{
			"error": "invalid payment processor",
		})
		return
	}

	// Get the related booking.
	bookings, err := ha.cfg.Ticketing.Bookings(&ticketing.BookingsFilters{
		BookingID: id,
	})

	if err != nil {
		ha.responseInternalServerError(w, err.Error())
		return
	}

	if bookings == nil || len(bookings.Items) != 1 || bookings.Items[0].UserID != user.ID {
		ha.responseNotFound(w, "")
		return
	}

	booking := bookings.Items[0]

	// Now pay.
	result, err := ha.cfg.PaymentService.Pay(payload.Processor, payload.Info)

	if err != nil {
		// TODO: send proper status code.
		ha.responseJson(w, http.StatusBadRequest, &KV{
			"error": err.Error(),
		})
		return
	}

	// Create payment record in the DB.
	var paymentId int64
	err = ha.cfg.DB.Pool.QueryRow(
		context.TODO(),
		`INSERT INTO payments (booking_id, status, amount_cents, description)
		VALUES ($1, $2, $3)
		RETURNING id`,
		id, result.Status, booking.TotalAmountCents, result.Desciption,
	).Scan(&paymentId)

	if err != nil {
		ha.responseInternalServerError(w, err.Error())
		return
	}

	if result.Status == payment.StatusFailed {
		// TODO: send proper status code.
		ha.responseJson(w, http.StatusBadRequest, &KV{
			"error": "failed to make a payment, please try again later.",
		})
		return
	}

	// Mark booking as confirmed if payment succeeded.
	if err := booking.Confirm(&ticketing.ConfirmParams{
		Note: "User paid the price.",
	}); err != nil {
		ha.responseInternalServerError(w, err.Error())
		return
	}

	ha.responseJson(w, http.StatusOK, &KV{
		"status": "success",
	})
}
