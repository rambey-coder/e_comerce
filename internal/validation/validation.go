package validation

import (
	"e_comerce/internal/apperror"
	"e_comerce/internal/model"
	"regexp"
	"strings"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,6}$`)

func ValidateUserRequest(req model.UserRequest) error {
	if len(strings.TrimSpace(req.FirstName)) == 0 {
		return apperror.ErrInvalidFirstName
	}
	if len(strings.TrimSpace(req.LastName)) == 0 {
		return apperror.ErrInvalidLastName
	}
	if err := validateRole(req.Role); err != nil {
		return err
	}

	if err := validatePassword(req.Password); err != nil {
		return err
	}
	if err := validateMail(req.Email); err != nil {
		return err
	}
	return nil
}

func validateRole(r model.Role) error {
	switch strings.ToLower(strings.TrimSpace(string(r))) {
	case string(model.Admin), string(model.Member):
		return nil
	}
	return apperror.ErrInvalidRole
}

func validateMail(m string) error {
	if len(strings.TrimSpace(m)) == 0 {
		return apperror.ErrInvalidEmail
	} else if !emailRegex.MatchString(strings.TrimSpace(m)) {
		return apperror.ErrInvalidEmail
	}
	return nil
}

func validatePassword(p string) error {
	if len(strings.TrimSpace(p)) == 0 {
		return apperror.ErrInvalidPassword
	} else if len(strings.TrimSpace(p)) < 8 {
		return apperror.ErrPasswordTooShort
	}

	return nil
}

func ValidateLoginReq(req model.LoginRequest) error {
	if err := validatePassword(req.Password); err != nil {
		return err
	}
	if err := validateMail(req.Email); err != nil {
		return err
	}
	return nil
}

func ValidateProductReq(req model.ProductWithInventoryRequest) error {
	if len(strings.TrimSpace(req.Name)) == 0 {
		return apperror.ErrInvalidProductName
	}
	if len(strings.TrimSpace(req.Sku)) == 0 {
		return apperror.ErrInvalidProductSku
	}
	if req.PriceKobo <= 0 {
		return apperror.ErrInvalidProductPrice
	}
	if req.Quantity <= 0 {
		return apperror.ErrInvalidProductQuantity
	}
	return nil
}


