package apperror

import "errors"

var (
	ErrProductNotFound        = errors.New("product not found")
	ErrInsufficientStock      = errors.New("insuficient stock")
	ErrOrderNotCancellable    = errors.New("you can't cancel the order, it may have been completed or already cancelled")
	ErrOrderNotFound          = errors.New("order not found")
	ErrIdempotencyKeyMissing  = errors.New("idempotency key missing")
	ErrIdempotencyKeyConflict = errors.New("idempotency key conflict")
	ErrInvalidQuantity        = errors.New("invalid quantity")
	ErrInvalidOrderLineItems  = errors.New("invalid order line item")
	ErrInvalidCredentials     = errors.New("invalid email or password")
	ErrUnauthorized           = errors.New("unauthorized")
	ErrForbidden              = errors.New("forbidden")
	ErrTokenExpired           = errors.New("token expired")
	ErrTokenInvalid           = errors.New("invalid token")
	ErrEmailTaken             = errors.New("email already registered")
	ErrInvalidRole            = errors.New("role must be either member of admin")
	ErrInvalidPassword        = errors.New("invalid password; password must not be less than 8 chars or more than 70 chars")
	ErrForbiddenOrderAccess   = errors.New("you are not allowed to access this order")

	// Validation Errors
	ErrRequiredField    = errors.New("this field is required")
	ErrInvalidFirstName = errors.New("first name is required")
	ErrInvalidLastName  = errors.New("last name is required")
	ErrInvalidEmail     = errors.New("invalid email format")
	ErrPasswordTooShort = errors.New("password must be at least 8 characters")

	// User Error
	ErrProductAlreadyExist    = errors.New("product already exists")
	ErrInvalidProductName     = errors.New("product name is required")
	ErrInvalidProductSku      = errors.New("product sku is required")
	ErrInvalidProductPrice    = errors.New("product price must be greater than 0")
	ErrInvalidProductQuantity = errors.New("initial quantity must be greater than 0")
	ErrOrderAlreadyCanceled = errors.New("order has already been canceled")
	ErrStatusRequestEntityTooLarge = errors.New("request entity too large")
)