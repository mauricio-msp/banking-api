package services

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mauricio-msp/banking-api/internal/domain"
	"github.com/mauricio-msp/banking-api/internal/repositories"
)

type AccountService struct {
	pool *pgxpool.Pool
}

func NewAccountService(pool *pgxpool.Pool) *AccountService {
	return &AccountService{
		pool: pool,
	}
}

// private aux functions
func findAccountOrFail(ctx context.Context, repo *repositories.AccountRepository, id uuid.UUID) (*domain.Account, error) {
	account, err := repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrAccountNotFound) {
			return nil, domain.ErrAccountNotFound
		}
		return nil, err
	}
	return account, nil
}

func handleDeposit(
	ctx context.Context,
	account *domain.Account,
	amount float64,
	personalRepo *repositories.PersonalAccountRepository,
	businessRepo *repositories.BusinessAccountRepository,
) error {
	switch account.Category {
	case "personal":
		if err := account.PersonalAccount.Deposit(amount); err != nil {
			return mapToDomainAccountError(err)
		}

		err := personalRepo.UpdateBalance(ctx, account.PersonalAccount)
		if err != nil {
			return err
		}
		return nil
	case "business":
		if err := account.BusinessAccount.Deposit(amount); err != nil {
			return mapToDomainAccountError(err)
		}

		err := businessRepo.UpdateBalance(ctx, account.BusinessAccount)
		if err != nil {
			return err
		}
		return nil
	default:
		return domain.ErrInvalidCategory
	}
}

func handleWithdraw(
	ctx context.Context,
	account *domain.Account,
	amount float64,
	personalRepo *repositories.PersonalAccountRepository,
	businessRepo *repositories.BusinessAccountRepository,
) error {
	switch account.Category {
	case "personal":
		if err := account.PersonalAccount.Withdraw(amount); err != nil {
			return mapToDomainAccountError(err)
		}

		err := personalRepo.UpdateBalance(ctx, account.PersonalAccount)
		if err != nil {
			return err
		}
		return nil
	case "business":
		if err := account.BusinessAccount.Withdraw(amount); err != nil {
			return mapToDomainAccountError(err)
		}

		err := businessRepo.UpdateBalance(ctx, account.BusinessAccount)
		if err != nil {
			return err
		}
		return nil
	default:
		return domain.ErrInvalidCategory
	}
}

func mapToDomainAccountError(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidAmount):
		return domain.ErrInvalidAmount
	case errors.Is(err, domain.ErrInsufficientFunds):
		return domain.ErrInsufficientFunds
	default:
		return err
	}
}

// services
func (as *AccountService) CreateAccount(ctx context.Context, account *domain.Account) (uuid.UUID, error) {
	tx, err := as.pool.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback(ctx)

	accountRepo := repositories.NewAccountRepository(tx)
	personalRepo := repositories.NewPersonalAccountRepository(tx)
	businessRepo := repositories.NewBusinessAccountRepository(tx)

	// Create base account in (accounts)
	id, err := accountRepo.Create(ctx, account)
	if err != nil {
		return uuid.Nil, err
	}
	account.ID = id

	switch account.Category {
	case "personal":
		if account.PersonalAccount == nil {
			return uuid.Nil, errors.New("missing personal account data")
		}

		account.PersonalAccount.ID = id
		account.PersonalAccount.Category = "personal"

		err := personalRepo.Create(ctx, account.PersonalAccount)
		if err != nil {
			if errors.Is(err, domain.ErrDuplicatedEmail) {
				return uuid.Nil, domain.ErrDuplicatedEmail
			}
			return uuid.Nil, err
		}
	case "business":
		if account.BusinessAccount == nil {
			return uuid.Nil, errors.New("missing personal account data")
		}

		account.BusinessAccount.ID = id
		account.BusinessAccount.Category = "business"

		err := businessRepo.Create(ctx, account.BusinessAccount)
		if err != nil {
			if errors.Is(err, domain.ErrDuplicatedEmail) {
				return uuid.Nil, domain.ErrDuplicatedEmail
			}
			return uuid.Nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, err
	}

	return account.ID, nil
}

func (as *AccountService) GetBalanceAccount(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	accountRepo := repositories.NewAccountRepository(as.pool)

	account, err := findAccountOrFail(ctx, accountRepo, id)
	if err != nil {
		return nil, err
	}

	return account, nil
}

func (as *AccountService) DepositIntoAccount(ctx context.Context, id uuid.UUID, amount float64) error {
	tx, err := as.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	accountRepo := repositories.NewAccountRepository(tx)
	personalRepo := repositories.NewPersonalAccountRepository(tx)
	businessRepo := repositories.NewBusinessAccountRepository(tx)

	account, err := findAccountOrFail(ctx, accountRepo, id)
	if err != nil {
		return err
	}

	if err := handleDeposit(ctx, account, amount, personalRepo, businessRepo); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

func (as *AccountService) WithdrawFromAccount(ctx context.Context, id uuid.UUID, amount float64) error {
	tx, err := as.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	accountRepo := repositories.NewAccountRepository(tx)
	personalRepo := repositories.NewPersonalAccountRepository(tx)
	businessRepo := repositories.NewBusinessAccountRepository(tx)

	account, err := findAccountOrFail(ctx, accountRepo, id)
	if err != nil {
		return err
	}

	if err := handleWithdraw(ctx, account, amount, personalRepo, businessRepo); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

func (as *AccountService) TransferBetweenAccount(ctx context.Context, fromID, toID uuid.UUID, amount float64) error {
	tx, err := as.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	accountRepo := repositories.NewAccountRepository(tx)
	personalRepo := repositories.NewPersonalAccountRepository(tx)
	businessRepo := repositories.NewBusinessAccountRepository(tx)

	accountFrom, err := findAccountOrFail(ctx, accountRepo, fromID)
	if err != nil {
		if errors.Is(err, domain.ErrAccountNotFound) {
			return domain.ErrFromAccountNotFound
		}
		return err
	}

	accountTo, err := findAccountOrFail(ctx, accountRepo, toID)
	if err != nil {
		if errors.Is(err, domain.ErrAccountNotFound) {
			return domain.ErrToAccountNotFound
		}
		return err
	}

	if err := handleWithdraw(ctx, accountFrom, amount, personalRepo, businessRepo); err != nil {
		if errors.Is(err, domain.ErrInsufficientFunds) {
			return domain.ErrInsufficientFundsOriginAccount
		}
		return err
	}

	if err := handleDeposit(ctx, accountTo, amount, personalRepo, businessRepo); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

func (as *AccountService) DeleteAccount(ctx context.Context, id uuid.UUID) error {
	accountRepo := repositories.NewAccountRepository(as.pool)

	err := accountRepo.Delete(ctx, id)
	if err != nil {
		return err
	}

	return nil
}
