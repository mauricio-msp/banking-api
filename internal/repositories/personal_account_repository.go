package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	pgstore "github.com/mauricio-msp/banking-api/database"
	"github.com/mauricio-msp/banking-api/internal/domain"
)

type PersonalAccountRepository struct {
	queries *pgstore.Queries
}

func NewPersonalAccountRepository(db pgstore.DBTX) *PersonalAccountRepository {
	return &PersonalAccountRepository{
		queries: pgstore.New(db),
	}
}

func (par *PersonalAccountRepository) Create(ctx context.Context, personalAccount *domain.PersonalAccount) error {
	args := pgstore.CreatePersonalAccountParams{
		ID:            personalAccount.ID,
		FullName:      personalAccount.FullName,
		Email:         personalAccount.Email,
		PhoneNumber:   pgtype.Text{String: personalAccount.PhoneNumber, Valid: true},
		Category:      personalAccount.Category,
		Age:           int32(personalAccount.Age),
		MonthlyIncome: personalAccount.MonthlyIncome,
	}

	_, err := par.queries.CreatePersonalAccount(ctx, args)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrDuplicatedEmail
		}
		return err
	}

	return nil
}

func (par *PersonalAccountRepository) UpdateBalance(ctx context.Context, personalAccount *domain.PersonalAccount) error {
	_, err := par.queries.GetBalancePersonalAccount(ctx, personalAccount.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrAccountNotFound
		}
		return err
	}

	args := pgstore.UpdateBalancePersonalAccountParams{
		ID:        personalAccount.ID,
		Balance:   personalAccount.Balance,
		UpdatedAt: pgtype.Timestamptz{Time: personalAccount.UpdatedAt, Valid: true},
	}

	if err := par.queries.UpdateBalancePersonalAccount(ctx, args); err != nil {
		return err
	}

	return nil
}
