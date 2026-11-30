package router

import (
	"e_comerce/internal/handler"
	"e_comerce/internal/middleware"
	"e_comerce/internal/model"
	"net/http"
)

type ProductRouter struct {
	handler *handler.Handler
}

func NewProductRouter(handler *handler.Handler) *ProductRouter {
	return &ProductRouter{handler: handler}
}

func (r *ProductRouter) RegisterProductRoutes(mux *http.ServeMux) http.Handler {
	mux.Handle("POST /products", middleware.RoleGate(r.handler.CreateProduct, string(model.Admin)))
	mux.Handle("GET /products", middleware.Auth(r.handler.ListProducts))
	mux.Handle("GET /products/{id}", middleware.Auth(r.handler.GetProduct))
	mux.Handle("GET /reports/top-products", middleware.RoleGate(r.handler.TopProducts, string(model.Admin)))

	return mux
}
