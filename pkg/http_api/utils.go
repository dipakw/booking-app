package http_api

import (
	"booking-app/core/payment"
	"encoding/json"
)

func makeCreditCardPaymentInfo(data json.RawMessage) *payment.CreditCardInfo {
	var info payment.CreditCardInfo

	if err := json.Unmarshal(data, &info); err != nil {
		return nil
	}

	return &info
}
