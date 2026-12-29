package http_api

import (
	"booking-app/core/payment"
	"booking-app/core/ticketing"
	"booking-app/core/utils"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
)

type paymentPayload struct {
	Processor      string          `json:"processor"`
	Info           json.RawMessage `json:"info"`
	IdempotencyKey string          `json:"idempotency_key"`
}

func (ha *HttpAPI) endpointPayment(w http.ResponseWriter, r *http.Request) {
	// Get the authenticated user.
	user := ha.getAuthenticatedUser(r)

	// Get the booking ID.
	// Assuming max 10 million bookings to save db hammering.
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

	// TODO: make this dynamic.
	if payload.Processor != "credit_card" {
		ha.responseJson(w, http.StatusBadRequest, &KV{
			"error": "only credit card payment is accepted",
		})
		return
	}

	if payload.IdempotencyKey == "" ||
		len(payload.IdempotencyKey) > 64 {
		ha.responseJson(w, http.StatusBadRequest, &KV{
			"error": "invalid idempotency key",
		})
		return
	}

	ctx := r.Context()

	// Start a transaction.
	tx, err := ha.cfg.DB.Pool.Begin(ctx)
	if err != nil {
		ha.responseInternalServerError(w, err.Error())
		return
	}

	defer tx.Rollback(ctx)

	// Lock the booking and retrieve its prepayment information.
	var (
		bookingStatus        string
		totalAmountCents     int64
		paymentStatusRef     *string
		idempotencyPaymentID *int64
	)

	err = tx.QueryRow(ctx, `
	SELECT
		b.status,
		b.total_amount_cents,

		(
			SELECT p.status
			FROM payments p
			WHERE p.booking_id = b.id
			AND p.idempotency_key = $3
			LIMIT 1
		) AS payment_status,

		(
			SELECT p.id
			FROM payments p
			WHERE p.booking_id = b.id
			AND p.idempotency_key = $3
			LIMIT 1
		) AS payment_id

	FROM bookings b
	WHERE b.id = $1
	AND b.user_id = $2
	FOR UPDATE OF b
	`,
		id,
		user.ID,
		payload.IdempotencyKey,
	).Scan(
		&bookingStatus,
		&totalAmountCents,
		&paymentStatusRef,
		&idempotencyPaymentID,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		ha.responseNotFound(w, "")
		return
	}

	if err != nil {
		ha.responseInternalServerError(w, err.Error())
		return
	}

	paymentStatus := ""

	if paymentStatusRef != nil {
		paymentStatus = *paymentStatusRef
	}

	if idempotencyPaymentID != nil {
		if paymentStatus == string(payment.StatusCaptured) {
			ha.responseJson(w, http.StatusOK, &KV{
				"status":     paymentStatus,
				"payment_id": *idempotencyPaymentID,
			})
			return
		}

		ha.responseJson(w, http.StatusBadRequest, &KV{
			"status":     paymentStatus,
			"payment_id": *idempotencyPaymentID,
			"error":      "previous payment attempt failed",
		})
		return
	}

	if paymentStatus == string(payment.StatusCaptured) {
		ha.responseUnprocessableEntity(w, "this booking is already paid")
		return
	}

	if bookingStatus != string(ticketing.BookingStatusPending) {
		ha.responseUnprocessableEntity(w, "only a pending booking can be paid")
		return
	}

	// Now pay.
	result, err := ha.cfg.PaymentService.Pay(
		payload.Processor,
		totalAmountCents,
		makeCreditCardPaymentInfo(payload.Info),
	)

	if err != nil {
		// TODO: send proper status code.
		ha.responseJson(w, http.StatusBadRequest, &KV{
			"error": err.Error(),
		})
		return
	}

	if result == nil {
		ha.responseInternalServerError(w, "empty payment processor result")
		return
	}

	if result.Status != payment.StatusCaptured && result.Status != payment.StatusFailed {
		ha.responseInternalServerError(w, "invalid payment processor result")
		return
	}

	// Create payment record in the DB.
	var paymentId int64
	err = tx.QueryRow(
		ctx,
		`INSERT INTO payments (booking_id, processor, idempotency_key, status, amount_cents, description)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`,
		id, payload.Processor, payload.IdempotencyKey, result.Status, totalAmountCents, result.Desciption,
	).Scan(&paymentId)

	if err != nil {
		ha.responseInternalServerError(w, err.Error())
		return
	}

	if result.Status == payment.StatusFailed {
		if err := tx.Commit(ctx); err != nil {
			ha.responseInternalServerError(w, err.Error())
			return
		}

		// TODO: send proper status code.
		ha.responseJson(w, http.StatusBadRequest, &KV{
			"status":     payment.StatusFailed,
			"payment_id": paymentId,
			"error":      "failed to make a payment, please try again later.",
		})
		return
	}

	// Confirm the booking since the payment was successful.
	err = ha.cfg.Ticketing.ConfirmBooking(&ticketing.BookingConfirmParams{
		ID:  id,
		Tx:  tx,
		Ctx: ctx,
	})

	if err != nil {
		ha.responseInternalServerError(w, "failed to confirm the booking")
		return
	}

	// Commit the DB changes.
	if err := tx.Commit(ctx); err != nil {
		ha.responseInternalServerError(w, err.Error())
		return
	}

	ha.responseJson(w, http.StatusOK, &KV{
		"status":     "success",
		"payment_id": paymentId,
	})
}
