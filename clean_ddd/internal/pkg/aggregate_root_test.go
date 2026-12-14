package pkg_test

import (
	"clean_ddd_module/internal/pkg"
	"errors"
	"fmt"
	"time"
)

type baseEvent struct{ at time.Time }

func newBaseEvent() baseEvent { return baseEvent{at: time.Now()} }

func (e baseEvent) OccurredAt() time.Time { return e.at }

// ----- Concrete aggregate -----

type OrderSubmitted struct {
	baseEvent
	OrderID string
}

func (OrderSubmitted) EventName() string { return "order.submitted" }

type Order struct {
	pkg.AggregateRoot[string]
	status string
	lines  int
}

func NewOrder(id string) *Order {
	return &Order{
		AggregateRoot: pkg.NewAggregateRoot(id),
		status:        "draft",
	}
}

func (o *Order) AddLine() { o.lines++ }

func (o *Order) Submit() error {
	if o.status != "draft" {
		return errors.New("already submitted")
	}
	if o.lines == 0 {
		return errors.New("empty order")
	}
	o.status = "submitted"
	o.Record(OrderSubmitted{baseEvent: newBaseEvent(), OrderID: o.ID()})
	return nil
}

func ExampleAggregateRoot() {
	o := NewOrder("order-1")
	o.AddLine()
	if err := o.Submit(); err != nil {
		panic(err)
	}
	fmt.Println(o.ID(), o.Version())
	events := o.PullEvents()
	fmt.Println(events[0].EventName(), len(o.PullEvents()))
	// Output:
	// order-1 0
	// order.submitted 0
}
