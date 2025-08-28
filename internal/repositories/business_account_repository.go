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

type BusinessAccountRepository struct {
	queries *pgstore.Queries
}

func NewBusinessAccountRepository(db pgstore.DBTX) *BusinessAccountRepository {
	return &BusinessAccountRepository{
		queries: pgstore.New(db),
	}
}

func (bar *BusinessAccountRepository) Create(ctx context.Context, businessAccount *domain.BusinessAccount) error {
	args := pgstore.CreateBusinessAccountParams{
		ID:             businessAccount.ID,
		FantasyName:    businessAccount.FantasyName,
		CorporateEmail: businessAccount.CorporateEmail,
		PhoneNumber:    pgtype.Text{String: businessAccount.PhoneNumber, Valid: true},
		Category:       businessAccount.Category,
		Age:            int32(businessAccount.Age),
		Invoicing:      businessAccount.Invoicing,
	}

	_, err := bar.queries.CreateBusinessAccount(ctx, args)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrDuplicatedEmail
		}
		return err
	}

	return nil
}

func (bar *BusinessAccountRepository) UpdateBalance(ctx context.Context, BusinessAccount *domain.BusinessAccount) error {
	_, err := bar.queries.GetBalanceBusinessAccount(ctx, BusinessAccount.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrAccountNotFound
		}
		return err
	}

	args := pgstore.UpdateBalanceBusinessAccountParams{
		ID:        BusinessAccount.ID,
		Balance:   BusinessAccount.Balance,
		UpdatedAt: pgtype.Timestamptz{Time: BusinessAccount.UpdatedAt, Valid: true},
	}

	if err := bar.queries.UpdateBalanceBusinessAccount(ctx, args); err != nil {
		return err
	}

	return nil
}
