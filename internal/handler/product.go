package handler

import (
	"e_comerce/internal/model"
	"e_comerce/internal/utils"
	"net/http"
)

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {

	var req model.ProductWithInventoryRequest

	err := utils.LimitAndDecode(w, r, &req, 1<<20)
	if err != nil {
		utils.ErrorHandler(w, r, err)
		return
	}

	prd, err := h.product.CreateProduct(r.Context(), req)
	if err != nil {
		utils.ErrorHandler(w, r, err)
		return
	}
	utils.SuccessResponse(w, http.StatusCreated, "product created successfull", prd)

}

func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	res, err := h.product.ListProducts(r.Context())
	if err != nil {
		utils.ErrorHandler(w, r, err)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "product fetched successfull", res)
}

func (h *Handler) GetProduct(w http.ResponseWriter, r *http.Request) {
	id, err := utils.PathID(r, "id")
	if err != nil {
		utils.ErrorResponse(w, r, http.StatusBadRequest, err.Error())
		return
	}

	res, err := h.product.GetProductByID(r.Context(), int(id))
	if err != nil {
		utils.ErrorHandler(w, r, err)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "product fetched successfull", res)
}
