package handler

import (
	"e_comerce/internal/model"
	"e_comerce/internal/utils"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var req model.CreateOrderRequest

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	rawBody, err := io.ReadAll(r.Body)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			utils.ErrorResponse(w, r, http.StatusRequestEntityTooLarge, "request body too large")

			return
		}
		utils.ErrorResponse(w, r, http.StatusBadRequest, "invalid request")
		return

	}

	idmpKey := r.Header.Get("Idempotency-Key")
	if err := json.Unmarshal(rawBody, &req); err != nil {
		utils.ErrorResponse(w, r, http.StatusBadRequest, "invalid JSON body")
		return
	}

	claims, err := utils.GetClaims(r.Context())
	if err != nil {
		utils.ErrorHandler(w, r, err)
		return
	}

	res, err := h.order.PlaceOrder(r.Context(), req, idmpKey, rawBody, claims.UserID)
	if err != nil {
		utils.ErrorHandler(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(res.Status)
	w.Write(res.Body)

}

func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r, "id")

	if err != nil {
		utils.ErrorResponse(w, r, http.StatusBadRequest, err.Error())
		return
	}

	claims, err := utils.GetClaims(r.Context())
	if err != nil {
		utils.ErrorHandler(w, r, err)
		return
	}

	res, err := h.order.GetOrder(r.Context(), claims.UserID, model.Role(claims.Role), int(id))

	if err != nil {
		utils.ErrorHandler(w, r, err)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "order fetched successfully!", res)
}

func (h *Handler) ListOrder(w http.ResponseWriter, r *http.Request) {

	res, err := h.order.ListOrders(r.Context())

	if err != nil {
		utils.ErrorHandler(w, r, err)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "order fetched successfully!", res)
}

func (h *Handler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r, "id")

	if err != nil {
		utils.ErrorResponse(w, r, http.StatusBadRequest, err.Error())
		return
	}

	claims, err := utils.GetClaims(r.Context())
	if err != nil {
		utils.ErrorHandler(w, r, err)
		return
	}

	res, err := h.order.CancelOrder(r.Context(), claims.UserID, model.Role(claims.Role), int(id))

	if err != nil {
		utils.ErrorHandler(w, r, err)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "order cancelled successfully!", res)
}

func (h *Handler) TopProducts(w http.ResponseWriter, r *http.Request) {
	limit, err := utils.QueryInt(r, "limit", 30)
	if err != nil {
		utils.ErrorResponse(w, r, http.StatusBadRequest, err.Error())
		return
	}

	page, err := utils.QueryInt(r, "page", 1)
	if err != nil {
		utils.ErrorResponse(w, r, http.StatusBadRequest, err.Error())
		return
	}

	prd, err := h.order.TopProducts(r.Context(), limit, page)
	if err != nil {
		utils.ErrorHandler(w, r, err)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "top products fetched successfully!", prd)

}
