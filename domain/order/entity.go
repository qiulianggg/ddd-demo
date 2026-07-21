// Package order 订单领域包，包含订单聚合根及相关实体、值对象
package order

import (
	"errors"
	"time"
)

// OrderStatus 订单状态类型
type OrderStatus string

const (
	// StatusPending 待支付
	StatusPending OrderStatus = "pending"
	// StatusPaid 已支付
	StatusPaid OrderStatus = "paid"
	// StatusShipped 已发货
	StatusShipped OrderStatus = "shipped"
	// StatusCompleted 已完成
	StatusCompleted OrderStatus = "completed"
	// StatusCancelled 已取消
	StatusCancelled OrderStatus = "cancelled"
)

// OrderID 订单ID值对象
type OrderID string

// CustomerID 客户ID值对象
type CustomerID string

// Money 金额值对象（不可变）
type Money struct {
	Amount   int64  // 分为单位
	Currency string // 货币代码，如 CNY
}

// Add 两个金额相加
func (m Money) Add(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, errors.New("currency mismatch")
	}
	return Money{Amount: m.Amount + other.Amount, Currency: m.Currency}, nil
}

// OrderItem 订单行项（实体）
type OrderItem struct {
	ProductID   string
	ProductName string
	Quantity    int
	UnitPrice   Money
}

// Subtotal 计算行项小计
func (i *OrderItem) Subtotal() Money {
	return Money{Amount: i.UnitPrice.Amount * int64(i.Quantity), Currency: i.UnitPrice.Currency}
}

// Order 订单聚合根
type Order struct {
	id         OrderID
	customerID CustomerID
	items      []*OrderItem
	status     OrderStatus
	createdAt  time.Time
	updatedAt  time.Time
	events     []DomainEvent
}

// NewOrder 创建新订单
func NewOrder(id OrderID, customerID CustomerID) (*Order, error) {
	if id == "" {
		return nil, errors.New("order id is required")
	}
	if customerID == "" {
		return nil, errors.New("customer id is required")
	}
	now := time.Now()
	o := &Order{
		id:         id,
		customerID: customerID,
		status:     StatusPending,
		createdAt:  now,
		updatedAt:  now,
	}
	o.addEvent(OrderCreatedEvent{OrderID: id, CustomerID: customerID, OccurredAt: now})
	return o, nil
}

// ID 返回订单ID
func (o *Order) ID() OrderID { return o.id }

// CustomerID 返回客户ID
func (o *Order) CustomerID() CustomerID { return o.customerID }

// Status 返回当前状态
func (o *Order) Status() OrderStatus { return o.status }

// Items 返回订单行项列表（只读副本）
func (o *Order) Items() []*OrderItem {
	cp := make([]*OrderItem, len(o.items))
	copy(cp, o.items)
	return cp
}

// CreatedAt 返回创建时间
func (o *Order) CreatedAt() time.Time { return o.createdAt }

// AddItem 向订单中添加商品
func (o *Order) AddItem(item *OrderItem) error {
	if o.status != StatusPending {
		return errors.New("can only add items to pending order")
	}
	if item.Quantity <= 0 {
		return errors.New("quantity must be positive")
	}
	o.items = append(o.items, item)
	o.updatedAt = time.Now()
	return nil
}

// TotalAmount 计算订单总金额
func (o *Order) TotalAmount() (Money, error) {
	if len(o.items) == 0 {
		return Money{}, errors.New("order has no items")
	}
	total := Money{Amount: 0, Currency: o.items[0].UnitPrice.Currency}
	for _, item := range o.items {
		subtotal := item.Subtotal()
		var err error
		total, err = total.Add(subtotal)
		if err != nil {
			return Money{}, err
		}
	}
	return total, nil
}

// Pay 支付订单
func (o *Order) Pay() error {
	if o.status != StatusPending {
		return errors.New("only pending order can be paid")
	}
	if len(o.items) == 0 {
		return errors.New("cannot pay empty order")
	}
	o.status = StatusPaid
	o.updatedAt = time.Now()
	o.addEvent(OrderPaidEvent{OrderID: o.id, OccurredAt: o.updatedAt})
	return nil
}

// Ship 发货
func (o *Order) Ship() error {
	if o.status != StatusPaid {
		return errors.New("only paid order can be shipped")
	}
	o.status = StatusShipped
	o.updatedAt = time.Now()
	o.addEvent(OrderShippedEvent{OrderID: o.id, OccurredAt: o.updatedAt})
	return nil
}

// Cancel 取消订单
func (o *Order) Cancel() error {
	if o.status == StatusShipped || o.status == StatusCompleted || o.status == StatusCancelled {
		return errors.New("cannot cancel shipped, completed or already cancelled order")
	}
	o.status = StatusCancelled
	o.updatedAt = time.Now()
	o.addEvent(OrderCancelledEvent{OrderID: o.id, OccurredAt: o.updatedAt})
	return nil
}

// PullEvents 提取并清空领域事件
func (o *Order) PullEvents() []DomainEvent {
	evs := o.events
	o.events = nil
	return evs
}

func (o *Order) addEvent(e DomainEvent) {
	o.events = append(o.events, e)
}
