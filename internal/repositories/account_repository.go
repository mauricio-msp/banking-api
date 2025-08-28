package repositories

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	pgstore "github.com/mauricio-msp/banking-api/database"
	"github.com/mauricio-msp/banking-api/internal/domain"
)

type AccountRepository struct {
	queries *pgstore.Queries
}

func NewAccountRepository(db pgstore.DBTX) *AccountRepository {
	return &AccountRepository{
		queries: pgstore.New(db),
	}
}

func (ar *AccountRepository) Create(ctx context.Context, account *domain.Account) (uuid.UUID, error) {
	accountID, err := ar.queries.CreateAccount(ctx, account.Category)
	if err != nil {
		return uuid.Nil, err
	}

	return accountID, nil
}

func (ar *AccountRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	var account *domain.Account

	accountExists, err := ar.queries.GetAccountByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrAccountNotFound
		}
		return nil, err
	}

	if accountExists.Category == "personal" {
		account = &domain.Account{
			ID:       accountExists.ID,
			Category: accountExists.Category,
			PersonalAccount: &domain.PersonalAccount{
				ID:        accountExists.ID,
				FullName:  accountExists.Name,
				Balance:   accountExists.Balance,
				Email:     accountExists.Email,
				CreatedAt: accountExists.CreatedAt.Time,
				UpdatedAt: accountExists.UpdatedAt.Time,
			},
		}
	} else {
		account = &domain.Account{
			ID:       accountExists.ID,
			Category: accountExists.Category,
			BusinessAccount: &domain.BusinessAccount{
				ID:             accountExists.ID,
				FantasyName:    accountExists.Name,
				Balance:        accountExists.Balance,
				CorporateEmail: accountExists.Email,
				CreatedAt:      accountExists.CreatedAt.Time,
				UpdatedAt:      accountExists.UpdatedAt.Time,
			},
		}
	}

	return account, nil
}

func (ar *AccountRepository) Delete(ctx context.Context, id uuid.UUID) error {
	err := ar.queries.DeleteAccount(ctx, id)
	if err != nil {
		return err
	}
	return nil
}
