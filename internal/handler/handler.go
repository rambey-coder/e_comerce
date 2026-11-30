package handler

import (
	"e_comerce/internal/repository"
	"e_comerce/internal/service"
)

type Handler struct {
	repo    *repository.Repository
	auth    *service.AuthService
	order   *service.OrderService
	product *service.ProductService
}

func NewHandler(repo *repository.Repository, auth *service.AuthService, order *service.OrderService, product *service.ProductService) *Handler {
	return &Handler{
		repo:    repo,
		auth:    auth,
		order:   order,
		product: product,
	}
}
