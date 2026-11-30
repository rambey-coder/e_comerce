package service

import (
	"cmp"
	"context"
	"crypto/sha256"
	"e_comerce/internal/apperror"
	"e_comerce/internal/model"
	"e_comerce/internal/repository"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type OrderService struct {
	repo *repository.Repository
}

func NewOrderService(repo *repository.Repository) *OrderService {
	return &OrderService{repo: repo}
}

func (s *OrderService) PlaceOrder(ctx context.Context, req model.CreateOrderRequest, idempotencyKey string, rawBody []byte, userId int64) (*model.PlaceOrderRes, error) {
	orderRes := &model.PlaceOrderRes{}
	var orderItems []model.OrderItem
	var totalPriceKobo uint64
	if len(strings.TrimSpace(idempotencyKey)) == 0 {
		return nil, apperror.ErrIdempotencyKeyMissing
	}

	if len(req.Items) == 0 {
		return nil, apperror.ErrInvalidOrderLineItems
	}

	seen := make(map[int64]bool)

	for _, i := range req.Items {
		if i.Quantity <= 0 {
			return nil, apperror.ErrInvalidQuantity
		}

		if seen[i.ProductId] || i.ProductId <= 0 {
			return nil, apperror.ErrInvalidOrderLineItems
		}
		seen[i.ProductId] = true
	}

	sum := sha256.Sum256(rawBody)
	requestHash := hex.EncodeToString(sum[:])

	// 2. Sort req.Items by ProductId ascending
	slices.SortFunc(req.Items, func(a, b model.OrderItemReq) int {
		return cmp.Compare(a.ProductId, b.ProductId)
	})

	err := s.repo.WithTx(ctx, func(tx pgx.Tx) error {
		err := s.repo.AcquireLock(ctx, idempotencyKey, tx)
		if err != nil {
			return err
		}

		exits, err := s.repo.GetIdempotency(ctx, idempotencyKey, tx)
		if err != nil {
			return err
		}
		if exits != nil {
			if exits.UserId != userId || exits.RequestHash != requestHash {
				return apperror.ErrIdempotencyKeyConflict
			}
			orderRes = &model.PlaceOrderRes{
				Status: exits.ResponseStatus,
				Body:   exits.ResponseBody,
			}
			return nil
		}

		for _, i := range req.Items {
			prd, err := s.repo.GetProductActivePrice(ctx, i.ProductId, tx)
			if err != nil {
				return err
			}

			_, err = s.repo.DecrementInventory(ctx, tx, i.ProductId, int64(i.Quantity))
			if err != nil {
				return err
			}

			totalPriceKobo += prd.PriceKobo * uint64(i.Quantity)

			orderItems = append(orderItems, model.OrderItem{
				UnitPriceKobo: prd.PriceKobo,
				ProductId:     i.ProductId,
				Quantity:      i.Quantity,
			})

		}

		order, err := s.repo.CreateOrder(ctx, tx, userId, totalPriceKobo, model.StatusPending)
		if err != nil {
			return err
		}
		for _, oi := range orderItems {
			oi.OrderId = order.ID
			createdItem, err := s.repo.CreateOrderItem(ctx, tx, oi)
			if err != nil {
				return err
			}
			order.Items = append(order.Items, *createdItem)
		}

		respBytes, err := json.Marshal(order)
		if err != nil {
			return err
		}

		// utils.Response[*model.Order] res = {Success: true, Message: "order created", Data: order}

		idpKey := &model.IdempotencyKey{
			Key:            idempotencyKey,
			RequestHash:    requestHash,
			UserId:         userId,
			ResponseStatus: http.StatusCreated, ResponseBody: respBytes,
			CreatedAt: time.Now(),
		}

		storedBody, err := s.repo.SaveIdempotency(ctx, idempotencyKey, idpKey, tx)
		if err != nil {
			return err
		}

		orderRes = &model.PlaceOrderRes{Status: http.StatusCreated, Body: storedBody}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return orderRes, nil
}

func (s *OrderService) CancelOrder(ctx context.Context, userId int64, role model.Role, orderId int) (*model.Order, error) {
	order := &model.Order{}

	err := s.repo.WithTx(ctx, func(tx pgx.Tx) error {
		odr, err := s.repo.GetOrderForUpdate(ctx, tx, orderId)
		if err != nil {
			return err
		}

		if odr != nil {
			if odr.UserId != userId && role != model.Admin {
				return apperror.ErrForbiddenOrderAccess
			}
			if odr.Status != model.StatusPending {
				return apperror.ErrOrderNotCancellable
			}

			itms, err := s.repo.GetOrderItems(ctx, orderId, tx)
			if err != nil {
				return err
			}
			if itms != nil {
				slices.SortFunc(itms, func(a, b *model.OrderItem) int {
					return cmp.Compare(a.ProductId, b.ProductId)
				})

				for _, i := range itms {
					_, err := s.repo.IncrementInventory(ctx, int(i.ProductId), i.Quantity, tx)
					if err != nil {
						return err
					}
				}
				cord, err := s.repo.CancelOrder(ctx, orderId, tx)
				if err != nil {
					return err
				}

				order = cord

				return nil
			}
		}
		return nil
	})

	if err != nil {
		return nil, err
	}
	return order, nil

}

func (s *OrderService) GetOrder(ctx context.Context, userID int64, role model.Role, orderID int) (*model.Order, error) {
	order, err := s.repo.GetOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}

	if order.UserId != userID && role != model.Admin {
		return nil, apperror.ErrForbiddenOrderAccess
	}

	return order, nil
}

func (s *OrderService) ListOrders(ctx context.Context) ([]*model.Order, error) {
	return s.repo.GetOrders(ctx)
}

func (s *OrderService) TopProducts(ctx context.Context, limit, page int) ([]*model.TopProduct, error) {
	if limit <= 0 {
		limit = 30
	}

	if page <= 0 {
		page = 1
	}

	offset := (page - 1) * limit

	return s.repo.TopProducts(ctx, limit, offset)
}
