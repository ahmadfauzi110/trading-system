package broker

import (
    "trading-system/internal/domain"
)

type EventPublisher interface {
    PublishOrder(order *domain.Order)
    PublishTrade(trade *domain.Trade)
    PublishTicker(ticker *domain.Ticker)
}

type NoopPublisher struct{}

type MultiPublisher struct {
    publishers []EventPublisher
}

func NewPublisher(publishers ...EventPublisher) EventPublisher {
    if len(publishers) == 0 {
        return NoopPublisher{}
    }
    if len(publishers) == 1 {
        return publishers[0]
    }
    return MultiPublisher{publishers: publishers}
}

func (NoopPublisher) PublishOrder(order *domain.Order) {}
func (NoopPublisher) PublishTrade(trade *domain.Trade) {}
func (NoopPublisher) PublishTicker(ticker *domain.Ticker) {}

func (m MultiPublisher) PublishOrder(order *domain.Order) {
    for _, p := range m.publishers {
        p.PublishOrder(order)
    }
}

func (m MultiPublisher) PublishTrade(trade *domain.Trade) {
    for _, p := range m.publishers {
        p.PublishTrade(trade)
    }
}

func (m MultiPublisher) PublishTicker(ticker *domain.Ticker) {
    for _, p := range m.publishers {
        p.PublishTicker(ticker)
    }
}
