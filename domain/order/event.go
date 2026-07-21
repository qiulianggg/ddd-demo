package order

import "time"

// DomainEvent 领域事件接口
type DomainEvent interface {
	EventName() string
	OccurredTime() time.Time
}

// OrderCreatedEvent 订单创建事件
type OrderCreatedEvent struct {
	OrderID    OrderID
	CustomerID CustomerID
	OccurredAt time.Time
}

// EventName 返回事件名称
func (e OrderCreatedEvent) EventName() string { return "order.created" }

// OccurredTime 返回事件发生时间
func (e OrderCreatedEvent) OccurredTime() time.Time { return e.OccurredAt }

// OrderPaidEvent 订单支付事件
type OrderPaidEvent struct {
	OrderID    OrderID
	OccurredAt time.Time
}

// EventName 返回事件名称
func (e OrderPaidEvent) EventName() string { return "order.paid" }

// OccurredTime 返回事件发生时间
func (e OrderPaidEvent) OccurredTime() time.Time { return e.OccurredAt }

// OrderShippedEvent 订单发货事件
type OrderShippedEvent struct {
	OrderID    OrderID
	OccurredAt time.Time
}

// EventName 返回事件名称
func (e OrderShippedEvent) EventName() string { return "order.shipped" }

// OccurredTime 返回事件发生时间
func (e OrderShippedEvent) OccurredTime() time.Time { return e.OccurredAt }

// OrderCancelledEvent 订单取消事件
type OrderCancelledEvent struct {
	OrderID    OrderID
	OccurredAt time.Time
}

// EventName 返回事件名称
func (e OrderCancelledEvent) EventName() string { return "order.cancelled" }

// OccurredTime 返回事件发生时间
func (e OrderCancelledEvent) OccurredTime() time.Time { return e.OccurredAt }
