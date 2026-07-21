// Package persistence 提供基于内存的仓储实现
package persistence

import (
	"context"
	"errors"
	"sync"

	"github.com/jasonqqiu/ddd-demo/domain/order"
)

// InMemoryOrderRepository 内存订单仓储（开发/测试用）
type InMemoryOrderRepository struct {
	mu     sync.RWMutex
	orders map[order.OrderID]*order.Order
}

// NewInMemoryOrderRepository 创建内存订单仓储
func NewInMemoryOrderRepository() *InMemoryOrderRepository {
	return &InMemoryOrderRepository{
		orders: make(map[order.OrderID]*order.Order),
	}
}

// Save 保存订单
func (r *InMemoryOrderRepository) Save(_ context.Context, o *order.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.orders[o.ID()] = o
	return nil
}

// FindByID 按ID查询订单
func (r *InMemoryOrderRepository) FindByID(_ context.Context, id order.OrderID) (*order.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o, ok := r.orders[id]
	if !ok {
		return nil, errors.New("order not found")
	}
	return o, nil
}

// FindByCustomerID 按客户ID查询订单列表
func (r *InMemoryOrderRepository) FindByCustomerID(_ context.Context, customerID order.CustomerID) ([]*order.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var result []*order.Order
	for _, o := range r.orders {
		if o.CustomerID() == customerID {
			result = append(result, o)
		}
	}
	return result, nil
}
