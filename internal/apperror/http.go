package apperror

import (
	"context"
	"errors"
	"net/http"
)

func HTTPStatus(err error) int {
	switch {
	case err == nil:
		return http.StatusOK

	case errors.Is(err, ErrEmailTaken),
		errors.Is(err, ErrInsufficientStock),
		errors.Is(err, ErrOrderNotCancellable),
		errors.Is(err, ErrProductAlreadyExist),
		errors.Is(err, ErrOrderAlreadyCanceled):
		return http.StatusConflict

	case errors.Is(err, ErrIdempotencyKeyConflict):
		return http.StatusUnprocessableEntity

	case errors.Is(err, ErrInvalidPassword),
		errors.Is(err, ErrInvalidOrderLineItems),
		errors.Is(err, ErrInvalidRole),
		errors.Is(err, ErrIdempotencyKeyMissing),
		errors.Is(err, ErrInvalidQuantity),
		errors.Is(err, ErrRequiredField),
		errors.Is(err, ErrInvalidFirstName),
		errors.Is(err, ErrInvalidLastName),
		errors.Is(err, ErrInvalidEmail),
		errors.Is(err, ErrPasswordTooShort),
		errors.Is(err, ErrInvalidProductName),
		errors.Is(err, ErrInvalidProductSku),
		errors.Is(err, ErrInvalidProductPrice),
		errors.Is(err, ErrInvalidProductQuantity):
		return http.StatusBadRequest

	case errors.Is(err, ErrInvalidCredentials),
		errors.Is(err, ErrUnauthorized),
		errors.Is(err, ErrTokenExpired),
		errors.Is(err, ErrTokenInvalid):
		return http.StatusUnauthorized

	case errors.Is(err, ErrProductNotFound),
		errors.Is(err, ErrOrderNotFound):
		return http.StatusNotFound

	case errors.Is(err, ErrForbidden),
		errors.Is(err, ErrForbiddenOrderAccess):
		return http.StatusForbidden

	case errors.Is(err, context.DeadlineExceeded):
		return http.StatusGatewayTimeout
	case errors.Is(err, ErrStatusRequestEntityTooLarge):
		return http.StatusRequestEntityTooLarge

	default:
		return http.StatusInternalServerError
	}
}
