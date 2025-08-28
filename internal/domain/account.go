package domain

import (
	"github.com/google/uuid"
)

type Account struct {
	ID              uuid.UUID        `json:"id"`
	Category        string           `json:"category"` // "personal" ou "business"
	PersonalAccount *PersonalAccount `json:"-"`
	BusinessAccount *BusinessAccount `json:"-"`
}
