package service

import (
	"context"
	"e_comerce/internal/apperror"
	"e_comerce/internal/model"
	"e_comerce/internal/repository"
	"e_comerce/internal/validation"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo *repository.Repository
}

func NewAuthService(r *repository.Repository) *AuthService {
	return &AuthService{
		repo: r,
	}
}

func (s *AuthService) RegisterUser(ctx context.Context, req model.UserRequest) (*model.User, error) {
	if err := validation.ValidateUserRequest(req); err != nil {
		return nil, err
	}

	pass_hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	return s.repo.CreateUser(ctx, req, string(pass_hash))

}

func (s *AuthService) Login(ctx context.Context, req model.LoginRequest) (*model.LoginResponse, error) {
	if err := validation.ValidateLoginReq(req); err != nil {
		return nil, err
	}

	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}

	if err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, apperror.ErrInvalidCredentials
	}

	claims := model.Claims{
		UserID: user.ID,
		Role:   string(user.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return nil, err
	}

	userRes := model.User{
		ID:        user.ID,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
	}

	loginRes := &model.LoginResponse{
		Token: tokenString,
		User:  userRes,
	}

	return loginRes, nil

}

func (s *AuthService) GetProfile(ctx context.Context, id int64) (*model.User, error) {
	return s.repo.GetUserById(ctx, id)
}
