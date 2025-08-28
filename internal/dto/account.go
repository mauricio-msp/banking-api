package dto

import (
	"context"

	"github.com/google/uuid"
	"github.com/mauricio-msp/banking-api/internal/validator"
)

type CreateAccountRequest struct {
	//individual
	MonthlyIncome int    `json:"monthly_income"`
	FullName      string `json:"full_name"`
	Email         string `json:"email"`

	//business
	Invoicing      float64 `json:"invoicing"`
	FantasyName    string  `json:"fantasy_name"`
	CorporateEmail string  `json:"corporate_email"`

	//common
	Age         int    `json:"age"`
	PhoneNumber string `json:"phone_number"`
	Category    string `json:"category"`
}

type AccountResponse struct {
	ID             uuid.UUID `json:"id"`
	MonthlyIncome  int       `json:"monthly_income,omitempty"`  //personal
	FullName       string    `json:"full_name,omitempty"`       //personal
	Email          string    `json:"email,omitempty"`           //personal
	Invoicing      float64   `json:"invoicing,omitempty"`       //business
	FantasyName    string    `json:"fantasy_name,omitempty"`    //business
	CorporateEmail string    `json:"corporate_email,omitempty"` //business
	Age            int       `json:"age"`                       //common
	PhoneNumber    string    `json:"phone_number"`              //common
	Category       string    `json:"category"`                  //common
}

func (req *CreateAccountRequest) Validate(ctx context.Context) validator.Errors {
	var fields validator.Errors

	fields.Check(validator.MinAge(req.Age), "age", "você deve ter mais de 18 anos")
	fields.Check(validator.Matches(req.PhoneNumber, validator.OnlyNumbersRX), "phone_number", "deve conter apenas números")
	fields.Check(validator.NotBlank(req.Category), "category", "categoria é obrigatória")

	if req.Category == "personal" {
		fields.Check(validator.NotBlank(req.FullName), "full_name", "nome completo é obrigatório")
		fields.Check(validator.NotBlank(req.Email), "email", "email é obrigatório")
		fields.Check(validator.Matches(req.Email, validator.EmailRX), "email", "email deve ser um endereço válido")
		fields.Check(validator.GreaterThanZero(req.MonthlyIncome), "monthly_income", "renda mensal deve ser maior que zero")
	}

	if req.Category == "business" {
		fields.Check(validator.NotBlank(req.FantasyName), "fantasy_name", "nome fantasia é obrigatório")
		fields.Check(validator.NotBlank(req.CorporateEmail), "corporate_email", "email corporativo é obrigatório")
		fields.Check(validator.Matches(req.CorporateEmail, validator.EmailRX), "corporate_email", "email corporativo deve ser um endereço válido")
		fields.Check(validator.GreaterThanZero(req.Invoicing), "invoicing", "faturamento anual deve ser maior que zero")
	}

	return fields
}
