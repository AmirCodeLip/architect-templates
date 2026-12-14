package pkg

import "time"

type DomainEvent interface {
	EventName() string
	OccurredAt() time.Time
}

type AggregateRoot[T any] struct {
	id      T
	version int
	events  []DomainEvent
}

func NewAggregateRoot[T any](id T) AggregateRoot[T] {
	return AggregateRoot[T]{id: id}
}

func (a *AggregateRoot[T]) ID() T {
	return a.id
}

func (a *AggregateRoot[T]) Version() int {
	return a.version
}

func (a *AggregateRoot[T]) IncrementVersion() {
	a.version++
}

func (a *AggregateRoot[T]) Record(e DomainEvent) {
	a.events = append(a.events, e)
}

func (a *AggregateRoot[T]) PullEvents() []DomainEvent {
	evts := a.events
	a.events = nil
	return evts
}
