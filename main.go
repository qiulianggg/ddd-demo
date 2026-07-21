// Package main DDD 电商订单 demo 入口
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/jasonqqiu/ddd-demo/application/orderapp"
	"github.com/jasonqqiu/ddd-demo/infrastructure/event"
	"github.com/jasonqqiu/ddd-demo/infrastructure/persistence"
)

func main() {
	repo := persistence.NewInMemoryOrderRepository()
	publisher := event.NewLogEventPublisher()
	svc := orderapp.NewOrderService(repo, publisher)

	ctx := context.Background()

	// 下单
	cmd := orderapp.PlaceOrderCmd{
		OrderID:    "order-001",
		CustomerID: "customer-001",
		Items: []orderapp.OrderItemCmd{
			{ProductID: "p1", ProductName: "Go Programming Book", Quantity: 2, UnitPrice: 5900, Currency: "CNY"},
			{ProductID: "p2", ProductName: "Mechanical Keyboard", Quantity: 1, UnitPrice: 39900, Currency: "CNY"},
		},
	}
	if err := svc.PlaceOrder(ctx, cmd); err != nil {
		log.Fatalf("place order: %v", err)
	}
	fmt.Println("--- order placed ---")

	// 支付
	if err := svc.PayOrder(ctx, "order-001"); err != nil {
		log.Fatalf("pay order: %v", err)
	}
	fmt.Println("--- order paid ---")

	// 发货
	if err := svc.ShipOrder(ctx, "order-001"); err != nil {
		log.Fatalf("ship order: %v", err)
	}
	fmt.Println("--- order shipped ---")

	// 尝试取消已发货订单（期望报错）
	if err := svc.CancelOrder(ctx, "order-001"); err != nil {
		fmt.Printf("cancel failed (expected): %v\n", err)
	}
}
