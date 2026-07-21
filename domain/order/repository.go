package order

import "context"

// Repository 订单仓储接口（领域层定义，基础设施层实现）
type Repository interface {
	// Save 保存或更新订单
	Save(ctx context.Context, order *Order) error
	// FindByID 按ID查询订单
	FindByID(ctx context.Context, id OrderID) (*Order, error)
	// FindByCustomerID 按客户ID查询订单列表
	FindByCustomerID(ctx context.Context, customerID CustomerID) ([]*Order, error)
}

// EventPublisher 领域事件发布接口
type EventPublisher interface {
	Publish(ctx context.Context, events []DomainEvent) error
}
