package apperror

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestHTTPStatus(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"nil error", nil, http.StatusOK},
		{"product not found", ErrProductNotFound, http.StatusNotFound},
		{"order not found", ErrOrderNotFound, http.StatusNotFound},
		{"order not cancellable", ErrOrderNotCancellable, http.StatusConflict},
		{"insufficient stock", ErrInsufficientStock, http.StatusConflict},
		{"Invalid quantity", ErrInvalidQuantity, http.StatusBadRequest},
		{"Invalid order line items", ErrInvalidOrderLineItems, http.StatusBadRequest},

		{"idempotency key conflict", ErrIdempotencyKeyConflict, http.StatusUnprocessableEntity},
		{"idempotency key missing", ErrIdempotencyKeyMissing, http.StatusBadRequest},

		{"unknown error", errors.New("unexpected db error"), http.StatusInternalServerError},

		{"invalid role", ErrInvalidRole, http.StatusBadRequest},
		{"invalid password", ErrInvalidPassword, http.StatusBadRequest},
		{"email taken", ErrEmailTaken, http.StatusConflict},
		{"invalid credentials", ErrInvalidCredentials, http.StatusUnauthorized},
		{"unauthorized", ErrUnauthorized, http.StatusUnauthorized},
		{"token expired", ErrTokenExpired, http.StatusUnauthorized},
		{"token invalid", ErrTokenInvalid, http.StatusUnauthorized},
		{"forbidden", ErrForbidden, http.StatusForbidden},
		{"context deadline exceeded", context.DeadlineExceeded, http.StatusGatewayTimeout},
		{"forbidden order access", ErrForbiddenOrderAccess, http.StatusForbidden},
		{"required field", ErrRequiredField, http.StatusBadRequest},
		{"invalid first name", ErrInvalidFirstName, http.StatusBadRequest},
		{"invalid last name", ErrInvalidLastName, http.StatusBadRequest},
		{"invalid email", ErrInvalidEmail, http.StatusBadRequest},
		{"password too short", ErrPasswordTooShort, http.StatusBadRequest},
		{"product already exist", ErrProductAlreadyExist, http.StatusConflict},
		{"invalid product name", ErrInvalidProductName, http.StatusBadRequest},
		{"invalid product sku", ErrInvalidProductSku, http.StatusBadRequest},
		{"invalid product price", ErrInvalidProductPrice, http.StatusBadRequest},
		{"invalid product quantity", ErrInvalidProductQuantity, http.StatusBadRequest},
		{"order already canceled", ErrOrderAlreadyCanceled, http.StatusConflict},
		{"request entity too large", ErrStatusRequestEntityTooLarge, http.StatusRequestEntityTooLarge},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := HTTPStatus(c.err)
			if got != c.want {
				t.Fatalf("want %v, got %v", c.want, got)
			}
		})
	}
}
