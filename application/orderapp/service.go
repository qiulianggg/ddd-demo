// Package orderapp 订单应用服务层，编排领域逻辑，不包含业务规则
package orderapp

import (
	"context"
	"fmt"

	"github.com/jasonqqiu/ddd-demo/domain/order"
)

// PlaceOrderCmd 下单命令
type PlaceOrderCmd struct {
	OrderID    string
	CustomerID string
	Items      []OrderItemCmd
}

// OrderItemCmd 订单行项命令
type OrderItemCmd struct {
	ProductID   string
	ProductName string
	Quantity    int
	UnitPrice   int64
	Currency    string
}

// OrderService 订单应用服务
type OrderService struct {
	repo      order.Repository
	publisher order.EventPublisher
}

// NewOrderService 创建订单应用服务
func NewOrderService(repo order.Repository, publisher order.EventPublisher) *OrderService {
	return &OrderService{repo: repo, publisher: publisher}
}

// PlaceOrder 下单
func (s *OrderService) PlaceOrder(ctx context.Context, cmd PlaceOrderCmd) error {
	o, err := order.NewOrder(order.OrderID(cmd.OrderID), order.CustomerID(cmd.CustomerID))
	if err != nil {
		return fmt.Errorf("create order: %w", err)
	}

	for _, ic := range cmd.Items {
		item := &order.OrderItem{
			ProductID:   ic.ProductID,
			ProductName: ic.ProductName,
			Quantity:    ic.Quantity,
			UnitPrice:   order.Money{Amount: ic.UnitPrice, Currency: ic.Currency},
		}
		if addErr := o.AddItem(item); addErr != nil {
			return fmt.Errorf("add item %s: %w", ic.ProductID, addErr)
		}
	}

	if err = s.repo.Save(ctx, o); err != nil {
		return fmt.Errorf("save order: %w", err)
	}
	return s.publisher.Publish(ctx, o.PullEvents())
}

// PayOrder 支付订单
func (s *OrderService) PayOrder(ctx context.Context, orderID string) error {
	o, err := s.repo.FindByID(ctx, order.OrderID(orderID))
	if err != nil {
		return fmt.Errorf("find order: %w", err)
	}

	if err = o.Pay(); err != nil {
		return fmt.Errorf("pay order: %w", err)
	}

	if err = s.repo.Save(ctx, o); err != nil {
		return fmt.Errorf("save order: %w", err)
	}
	return s.publisher.Publish(ctx, o.PullEvents())
}

// ShipOrder 发货
func (s *OrderService) ShipOrder(ctx context.Context, orderID string) error {
	o, err := s.repo.FindByID(ctx, order.OrderID(orderID))
	if err != nil {
		return fmt.Errorf("find order: %w", err)
	}

	if err = o.Ship(); err != nil {
		return fmt.Errorf("ship order: %w", err)
	}

	if err = s.repo.Save(ctx, o); err != nil {
		return fmt.Errorf("save order: %w", err)
	}
	return s.publisher.Publish(ctx, o.PullEvents())
}

// CancelOrder 取消订单
func (s *OrderService) CancelOrder(ctx context.Context, orderID string) error {
	o, err := s.repo.FindByID(ctx, order.OrderID(orderID))
	if err != nil {
		return fmt.Errorf("find order: %w", err)
	}

	if err = o.Cancel(); err != nil {
		return fmt.Errorf("cancel order: %w", err)
	}

	if err = s.repo.Save(ctx, o); err != nil {
		return fmt.Errorf("save order: %w", err)
	}
	return s.publisher.Publish(ctx, o.PullEvents())
}
