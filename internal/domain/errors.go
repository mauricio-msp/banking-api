package domain

import "errors"

var (
	ErrInvalidAmount                  = errors.New("invalid amount, must be greater than zero")
	ErrInsufficientFunds              = errors.New("insufficient funds for withdrawal")
	ErrInsufficientFundsOriginAccount = errors.New("not enough funds in origin account")
	ErrDuplicatedEmail                = errors.New("account with this email already exists")
	ErrAccountNotFound                = errors.New("account not found")
	ErrInvalidCategory                = errors.New("invalid account category, must be 'personal' or 'business'")
	ErrFromAccountNotFound            = errors.New("from account not found")
	ErrToAccountNotFound              = errors.New("to account not found")
)
