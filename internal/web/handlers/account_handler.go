package handlers

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/gorilla/csrf"
	"github.com/mauricio-msp/banking-api/internal/domain"
	"github.com/mauricio-msp/banking-api/internal/dto"
	"github.com/mauricio-msp/banking-api/internal/services"
	"github.com/mauricio-msp/banking-api/internal/utils"
)

type AccountHandler struct {
	service *services.AccountService
}

func NewAccountHandler(accountService *services.AccountService) *AccountHandler {
	return &AccountHandler{
		service: accountService,
	}
}

func (ah *AccountHandler) GetCSRFToken(w http.ResponseWriter, r *http.Request) {
	token := csrf.Token(r)

	utils.EncodeJson(w, r, http.StatusOK, map[string]any{
		"csrf_token": token,
	})
}

func (ah *AccountHandler) CreateAccountRoute(w http.ResponseWriter, r *http.Request) {
	data, problems, err := utils.DecodeJsonWithValidation[*dto.CreateAccountRequest](r)
	if err != nil {
		_ = utils.EncodeJson(w, r, http.StatusUnprocessableEntity, problems)
		return
	}

	var account *domain.Account

	switch data.Category {
	case "personal":
		account = &domain.Account{
			Category: data.Category,
			PersonalAccount: &domain.PersonalAccount{
				FullName:      data.FullName,
				Email:         data.Email,
				PhoneNumber:   data.PhoneNumber,
				Category:      data.Category,
				Age:           data.Age,
				MonthlyIncome: float64(data.MonthlyIncome),
			},
		}
	case "business":
		account = &domain.Account{
			Category: data.Category,
			BusinessAccount: &domain.BusinessAccount{
				FantasyName:    data.FantasyName,
				CorporateEmail: data.CorporateEmail,
				PhoneNumber:    data.PhoneNumber,
				Category:       data.Category,
				Age:            data.Age,
				Invoicing:      data.Invoicing,
			},
		}
	}

	id, err := ah.service.CreateAccount(r.Context(), account)
	if err != nil {
		if errors.Is(err, domain.ErrDuplicatedEmail) {
			utils.EncodeJson(w, r, http.StatusUnprocessableEntity, map[string]any{
				"error": "email already exists",
			})
			return
		}

		utils.EncodeJson(w, r, http.StatusInternalServerError, map[string]any{
			"error": "internal server error",
		})
		return
	}

	utils.EncodeJson(w, r, http.StatusCreated, map[string]uuid.UUID{"account_id": id})
}

func (ah *AccountHandler) GetBalanceRoute(w http.ResponseWriter, r *http.Request) {
	accountIDStr := chi.URLParam(r, "id")

	accountID, err := uuid.Parse(accountIDStr)
	if err != nil {
		utils.EncodeJson(w, r, http.StatusBadRequest, map[string]any{
			"error": "invalid customer ID format",
		})
		return
	}

	account, err := ah.service.GetBalanceAccount(r.Context(), accountID)

	if err != nil {
		if errors.Is(err, domain.ErrAccountNotFound) {
			utils.EncodeJson(w, r, http.StatusUnprocessableEntity, map[string]any{
				"error": "account not found",
			})
			return
		}

		utils.EncodeJson(w, r, http.StatusAccepted, map[string]any{
			"error": "internal server error",
		})
		return
	}

	if account.Category == "personal" {
		utils.EncodeJson(w, r, http.StatusOK, map[string]any{
			"id":         account.ID,
			"balance":    account.PersonalAccount.Balance,
			"updated_at": account.PersonalAccount.UpdatedAt,
		})
		return
	}

	if account.Category == "business" {
		utils.EncodeJson(w, r, http.StatusOK, map[string]any{
			"id":         account.ID,
			"balance":    account.BusinessAccount.Balance,
			"updated_at": account.BusinessAccount.UpdatedAt,
		})
		return
	}
}

func (ah *AccountHandler) DepositIntoAccountRoute(w http.ResponseWriter, r *http.Request) {
	data, problems, err := utils.DecodeJsonWithValidation[*dto.DepositRequest](r)
	if err != nil {
		_ = utils.EncodeJson(w, r, http.StatusUnprocessableEntity, problems)
		return
	}

	accountIDStr := chi.URLParam(r, "id")

	accountID, err := uuid.Parse(accountIDStr)
	if err != nil {
		utils.EncodeJson(w, r, http.StatusBadRequest, map[string]any{
			"error": "invalid account ID format",
		})
		return
	}

	err = ah.service.DepositIntoAccount(r.Context(), accountID, data.Amount)
	if err != nil {
		if errors.Is(err, domain.ErrAccountNotFound) {
			utils.EncodeJson(w, r, http.StatusUnprocessableEntity, map[string]any{
				"error": "account not found",
			})
			return
		}

		if errors.Is(err, domain.ErrInvalidAmount) {
			utils.EncodeJson(w, r, http.StatusBadRequest, map[string]any{
				"error": "invalid deposit amount",
			})
			return
		}

		utils.EncodeJson(w, r, http.StatusInternalServerError, map[string]any{
			"error": "internal server error",
		})
		return
	}

	utils.EncodeJson(w, r, http.StatusOK, map[string]any{
		"message": "amount deposited successfully",
	})
}

func (ah *AccountHandler) WithdrawFromAccountRoute(w http.ResponseWriter, r *http.Request) {
	data, problems, err := utils.DecodeJsonWithValidation[*dto.WithdrawRequest](r)
	if err != nil {
		_ = utils.EncodeJson(w, r, http.StatusUnprocessableEntity, problems)
		return
	}

	accountIDStr := chi.URLParam(r, "id")

	accountID, err := uuid.Parse(accountIDStr)
	if err != nil {
		utils.EncodeJson(w, r, http.StatusBadRequest, map[string]any{
			"error": "invalid account ID format",
		})
		return
	}

	err = ah.service.WithdrawFromAccount(r.Context(), accountID, data.Amount)
	if err != nil {
		if errors.Is(err, domain.ErrAccountNotFound) {
			utils.EncodeJson(w, r, http.StatusUnprocessableEntity, map[string]any{
				"error": "account not found",
			})
			return
		}

		if errors.Is(err, domain.ErrInvalidAmount) {
			utils.EncodeJson(w, r, http.StatusBadRequest, map[string]any{
				"error": "invalid deposit amount",
			})
			return
		}

		if errors.Is(err, domain.ErrInsufficientFunds) {
			utils.EncodeJson(w, r, http.StatusBadRequest, map[string]any{
				"error": "funds insufficient",
			})
			return
		}

		utils.EncodeJson(w, r, http.StatusInternalServerError, map[string]any{
			"error": "internal server error",
		})
		return
	}

	utils.EncodeJson(w, r, http.StatusOK, map[string]any{
		"message": "amount withdrawn successfully",
	})
}

func (ah *AccountHandler) TransferBetweenAccountsRoute(w http.ResponseWriter, r *http.Request) {
	data, problems, err := utils.DecodeJsonWithValidation[*dto.TransferRequest](r)
	if err != nil {
		_ = utils.EncodeJson(w, r, http.StatusUnprocessableEntity, problems)
		return
	}

	err = ah.service.TransferBetweenAccount(r.Context(), data.From, data.To, data.Amount)
	if err != nil {
		if errors.Is(err, domain.ErrFromAccountNotFound) {
			utils.EncodeJson(w, r, http.StatusUnprocessableEntity, map[string]any{
				"error": "source account not found",
			})
			return
		}
		if errors.Is(err, domain.ErrToAccountNotFound) {
			utils.EncodeJson(w, r, http.StatusUnprocessableEntity, map[string]any{
				"error": "destination account not found",
			})
			return
		}
		if errors.Is(err, domain.ErrInsufficientFundsOriginAccount) {
			utils.EncodeJson(w, r, http.StatusUnprocessableEntity, map[string]any{
				"error": "not enough funds in origin account",
			})
			return
		}

		utils.EncodeJson(w, r, http.StatusInternalServerError, map[string]any{
			"error": "internal server error",
		})
		return
	}

	utils.EncodeJson(w, r, http.StatusOK, map[string]any{
		"message": "transfer successfully",
	})
}

func (ah *AccountHandler) DeleteAccountRoute(w http.ResponseWriter, r *http.Request) {
	accountIDStr := chi.URLParam(r, "id")

	accountID, err := uuid.Parse(accountIDStr)
	if err != nil {
		utils.EncodeJson(w, r, http.StatusBadRequest, map[string]any{
			"error": "invalid account ID format",
		})
		return
	}

	err = ah.service.DeleteAccount(r.Context(), accountID)
	if err != nil {
		utils.EncodeJson(w, r, http.StatusInternalServerError, map[string]any{
			"error": "internal server error",
		})
		return
	}

	utils.EncodeJson(w, r, http.StatusInternalServerError, map[string]any{
		"message": "account deleted successfully",
	})
}
