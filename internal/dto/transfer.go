package dto

import (
	"context"

	"github.com/google/uuid"
	"github.com/mauricio-msp/banking-api/internal/validator"
)

type AmountRequest struct {
	Amount float64 `json:"amount"`
}

type DepositRequest struct {
	AmountRequest
}

type WithdrawRequest struct {
	AmountRequest
}

type TransferRequest struct {
	To     uuid.UUID `json:"to_id"`
	From   uuid.UUID `json:"from_id"`
	Amount float64   `json:"amount"`
}

func (req *AmountRequest) Validate(ctx context.Context) validator.Errors {
	var fields validator.Errors

	fields.Check(validator.GreaterThanZero(req.Amount), "amount", "o valor deve ser maior que R$0.00")

	return fields
}

func (req *TransferRequest) Validate(ctx context.Context) validator.Errors {
	var fields validator.Errors

	fields.Check(validator.GreaterThanZero(req.Amount), "amount", "o valor deve ser maior que R$0.00")

	return fields
}
