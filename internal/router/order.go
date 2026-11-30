package router

import (
	"e_comerce/internal/handler"
	"e_comerce/internal/middleware"
	"e_comerce/internal/model"
	"net/http"
)

type OrderRouter struct {
	handler *handler.Handler
}

func NewOrderRouter(h *handler.Handler) *OrderRouter {
	return &OrderRouter{handler: h}
}

func (r *OrderRouter) RegisterOrderRoutes(mux *http.ServeMux) http.Handler {
	mux.Handle("POST /orders", middleware.RoleGate(r.handler.CreateOrder, string(model.Member)))
	mux.Handle("POST /orders/{id}/cancel", middleware.Auth(r.handler.CancelOrder))
	mux.Handle("GET /orders", middleware.RoleGate(r.handler.ListOrder, string(model.Admin)))
	mux.Handle("GET /orders/{id}", middleware.Auth(r.handler.GetOrder))

	return mux
}
