package domain

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type BusinessAccount struct {
	ID             uuid.UUID    `json:"id"`
	FantasyName    string       `json:"fantasy_name"`
	CorporateEmail string       `json:"corporate_email"`
	PhoneNumber    string       `json:"phone_number,omitempty"`
	Age            int          `json:"age"`
	Invoicing      float64      `json:"invoicing"`
	Balance        float64      `json:"balance"`
	Category       string       `json:"category"` // sempre "business"
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
	mux            sync.RWMutex `json:"-"`
}

func (ba *BusinessAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	ba.mux.Lock()
	defer ba.mux.Unlock()

	ba.Balance += amount
	ba.UpdatedAt = time.Now()

	return nil
}

func (ba *BusinessAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	if amount > ba.Balance {
		return ErrInsufficientFunds
	}

	ba.mux.Lock()
	defer ba.mux.Unlock()

	ba.Balance -= amount
	ba.UpdatedAt = time.Now()

	return nil
}
