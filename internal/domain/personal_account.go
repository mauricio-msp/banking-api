package domain

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type PersonalAccount struct {
	ID            uuid.UUID    `json:"id"`
	FullName      string       `json:"full_name"`
	Email         string       `json:"email"`
	PhoneNumber   string       `json:"phone_number,omitempty"`
	Age           int          `json:"age"`
	MonthlyIncome float64      `json:"monthly_income"`
	Balance       float64      `json:"balance"`
	Category      string       `json:"category"` // sempre "personal"
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
	mux           sync.RWMutex `json:"-"`
}

func (pa *PersonalAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	pa.mux.Lock()
	defer pa.mux.Unlock()

	pa.Balance += amount
	pa.UpdatedAt = time.Now()

	return nil
}

func (pa *PersonalAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	if amount > pa.Balance {
		return ErrInsufficientFunds
	}

	pa.mux.Lock()
	defer pa.mux.Unlock()

	pa.Balance -= amount
	pa.UpdatedAt = time.Now()

	return nil
}
