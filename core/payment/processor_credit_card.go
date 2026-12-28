package payment

import (
	"errors"
	"fmt"
	"strings"
)

const (
	FailCardNumber = "1111111111111111"
)

type ProcessorCreditCard struct {
	info *ProcessorInfo
}

type CreditCardInfo struct {
	Number         string `json:"number"`
	PIN            string `json:"pin"`
	AmountUSDCents int64  `json:"amount_usd_cents"`
}

func NewProcessorCreditCard(info *ProcessorInfo) Processor {
	return &ProcessorCreditCard{
		info: info,
	}
}

func (p *ProcessorCreditCard) Info() *ProcessorInfo {
	return p.info
}

func (ci *CreditCardInfo) Validate() error {
	if ci.Number == "" {
		return errors.New("card number is required")
	}

	if len(ci.Number) != 16 || !isDigitsString(ci.Number) {
		return errors.New("card number must be 16 digits")
	}

	if ci.PIN == "" {
		return errors.New("pin number is required")
	}

	if len(ci.PIN) != 4 || !isDigitsString(ci.PIN) {
		return errors.New("the PIN number must be 4 digits")
	}

	if ci.AmountUSDCents < 0 {
		return errors.New("minimum payment amount is 0 cent.")
	}

	return nil
}

func (ci *CreditCardInfo) Normalize() *CreditCardInfo {
	ci.Number = strings.ReplaceAll(ci.Number, " ", "")
	ci.PIN = strings.Trim(ci.PIN, " ")

	return ci
}

func (p *ProcessorCreditCard) Process(data any) (*Result, error) {
	// 1. Check if the correct data type is received.
	info, ok := data.(*CreditCardInfo)
	if !ok {
		return nil, fmt.Errorf("data is not a valid CreditCardInfo")
	}

	// 2. Normalize the data
	info = info.Normalize()

	// 3. Validate the data.
	if err := info.Validate(); err != nil {
		return nil, err
	}

	// 4. Process the payment.
	result := &Result{
		Status:     StatusFailed,
		Desciption: fmt.Sprintf("The card number is \"%s\".", info.Number),
	}

	if info.Number == FailCardNumber {
		return result, fmt.Errorf("Paying with this card is forbidden.")
	}

	result.Status = StatusCaptured

	return result, nil
}
