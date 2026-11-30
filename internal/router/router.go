package router

import (
	"e_comerce/internal/handler"
	"e_comerce/internal/middleware"
	"net/http"
)

type Router struct {
	handler       *handler.Handler
	productRouter ProductRouter
	orderRouter   OrderRouter
}

func NewRouter(h *handler.Handler) *Router {
	return &Router{
		handler:       h,
		productRouter: *NewProductRouter(h),
		orderRouter:   *NewOrderRouter(h),
	}
}

func (r *Router) SetupRoutes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /auth/login", r.handler.Login)
	mux.HandleFunc("POST /auth/register", r.handler.Register)
	mux.Handle("GET /auth/me", middleware.Auth(r.handler.GetProfile))

	r.productRouter.RegisterProductRoutes(mux)
	r.orderRouter.RegisterOrderRoutes(mux)

	return mux
}
