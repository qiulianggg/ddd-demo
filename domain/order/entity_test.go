package order_test

import (
	"testing"

	"github.com/jasonqqiu/ddd-demo/domain/order"
)

func TestNewOrder_missingID(t *testing.T) {
	_, err := order.NewOrder("", "c1")
	if err == nil {
		t.Fatal("expected error for empty order id")
	}
}

func TestOrder_fullLifecycle(t *testing.T) {
	o, err := order.NewOrder("o1", "c1")
	if err != nil {
		t.Fatalf("new order: %v", err)
	}

	item := &order.OrderItem{
		ProductID:   "p1",
		ProductName: "Book",
		Quantity:    2,
		UnitPrice:   order.Money{Amount: 1000, Currency: "CNY"},
	}
	if err = o.AddItem(item); err != nil {
		t.Fatalf("add item: %v", err)
	}

	total, err := o.TotalAmount()
	if err != nil {
		t.Fatalf("total amount: %v", err)
	}
	if total.Amount != 2000 {
		t.Errorf("expected 2000, got %d", total.Amount)
	}

	if err = o.Pay(); err != nil {
		t.Fatalf("pay: %v", err)
	}
	if o.Status() != order.StatusPaid {
		t.Errorf("expected paid, got %s", o.Status())
	}

	if err = o.Ship(); err != nil {
		t.Fatalf("ship: %v", err)
	}

	// 已发货后取消应报错
	if err = o.Cancel(); err == nil {
		t.Error("expected error when cancelling shipped order")
	}
}

func TestOrder_cancelPending(t *testing.T) {
	o, _ := order.NewOrder("o2", "c1")
	if err := o.Cancel(); err != nil {
		t.Fatalf("cancel pending order: %v", err)
	}
	if o.Status() != order.StatusCancelled {
		t.Errorf("expected cancelled, got %s", o.Status())
	}
}

func TestOrder_payEmptyOrder(t *testing.T) {
	o, _ := order.NewOrder("o3", "c1")
	if err := o.Pay(); err == nil {
		t.Error("expected error when paying empty order")
	}
}

func TestOrder_domainEvents(t *testing.T) {
	o, _ := order.NewOrder("o4", "c1")
	_ = o.AddItem(&order.OrderItem{
		ProductID: "p1", Quantity: 1,
		UnitPrice: order.Money{Amount: 100, Currency: "CNY"},
	})
	_ = o.Pay()

	events := o.PullEvents()
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}
	if events[0].EventName() != "order.created" {
		t.Errorf("first event should be order.created")
	}
	if events[1].EventName() != "order.paid" {
		t.Errorf("second event should be order.paid")
	}

	// 再次 pull 应为空
	if len(o.PullEvents()) != 0 {
		t.Error("events should be cleared after pull")
	}
}
