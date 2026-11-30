package service

import (
	"context"
	"e_comerce/internal/model"
	"e_comerce/internal/repository"
	"e_comerce/internal/validation"

	"github.com/jackc/pgx/v5"
)

type ProductService struct {
	repo *repository.Repository
}

func NewProductService(r *repository.Repository) *ProductService {
	return &ProductService{
		repo: r,
	}
}

func (s *ProductService) CreateProduct(ctx context.Context, req model.ProductWithInventoryRequest) (*model.ProductWithStock, error) {

	var product *model.ProductWithStock

	if err := validation.ValidateProductReq(req); err != nil {
		return nil, err
	}

	err := s.repo.WithTx(ctx, func(tx pgx.Tx) error {
		prd_payload := model.ProductRequest{
			Name:      req.Name,
			Sku:       req.Sku,
			PriceKobo: req.PriceKobo,
		}

		prd, err := s.repo.CreateProduct(ctx, prd_payload, tx)
		if err != nil {
			return err
		}

		inv_payload := model.InventoryRequest{
			Quantity:  req.Quantity,
			ProductID: prd.ID,
		}

		inv, err := s.repo.CreateInventory(ctx, inv_payload, tx)
		if err != nil {
			return err
		}

		product = &model.ProductWithStock{
			Product:  *prd,
			Quantity: inv.Quantity,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return product, nil
}

func (s *ProductService) ListProducts(ctx context.Context) ([]*model.ProductWithStock, error) {
	return s.repo.GetProductsWithStock(ctx)
}

func (s *ProductService) GetProductByID(ctx context.Context, id int) (*model.ProductWithStock, error) {
	return s.repo.GetProductsWithStockByID(ctx, id)
}
