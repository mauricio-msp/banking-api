package domain

import (
	"context"

	"github.com/google/uuid"
)

type AccountOperation interface {
	Deposit(amount float64) error
	Withdraw(amount float64) error
}

type AccountRepository interface {
	Create(ctx context.Context, accountCategory string) error
	FindByID(ctx context.Context, accountID uuid.UUID) (*Account, error)
	Delete(ctx context.Context, accountID uuid.UUID) error
}

type PersonalAccountRepository interface {
	Create(ctx context.Context, account *PersonalAccount) error
	UpdateBalance(ctx context.Context, id uuid.UUID, amount float64) error
}

type BusinessAccountRepository interface {
	Create(ctx context.Context, account *BusinessAccount) error
	UpdateBalance(ctx context.Context, id uuid.UUID, amount float64) error
}
