package usecase

import (
    "trading-system/internal/broker"
    "trading-system/internal/domain"
    "trading-system/internal/monitoring"
    "trading-system/internal/store"
    "trading-system/internal/ws"
)

type TradingUsecase interface {
    CreateOrder(order *domain.Order) ([]*domain.Trade, error)
    GetOrders(stock, status string) []*domain.Order
    GetTrades(stock string, limit int) []*domain.Trade
    GetSnapshot(stock string) domain.MarketSnapshot
}

type tradingUsecase struct {
    store  *store.Store
    hub    *ws.Hub
    broker broker.EventPublisher
}

func NewTradingUsecase(store *store.Store, hub *ws.Hub, broker broker.EventPublisher) TradingUsecase {
    return &tradingUsecase{store: store, hub: hub, broker: broker}
}

func (u *tradingUsecase) CreateOrder(order *domain.Order) ([]*domain.Trade, error) {
    trades, err := u.store.MatchOrder(order)
    if err != nil {
        return nil, err
    }

    snapshot := u.store.GetSnapshot(order.Stock)
    u.hub.Broadcast(&domain.WSEvent{Type: "event", Channel: "market.order", Stock: order.Stock, Payload: order})
    u.hub.Broadcast(&domain.WSEvent{Type: "event", Channel: "market.ticker", Stock: order.Stock, Payload: snapshot.Ticker})
    u.broker.PublishOrder(order)
    u.broker.PublishTicker(snapshot.Ticker)

    for _, trade := range trades {
        u.hub.Broadcast(&domain.WSEvent{Type: "event", Channel: "market.trade", Stock: order.Stock, Payload: trade})
        u.broker.PublishTrade(trade)
    }

    monitoring.OrderCount.Inc()
    monitoring.TradeCount.Add(float64(len(trades)))

    return trades, nil
}

func (u *tradingUsecase) GetOrders(stock, status string) []*domain.Order {
    return u.store.GetOrders(stock, status)
}

func (u *tradingUsecase) GetTrades(stock string, limit int) []*domain.Trade {
    return u.store.GetTrades(stock, limit)
}

func (u *tradingUsecase) GetSnapshot(stock string) domain.MarketSnapshot {
    return u.store.GetSnapshot(stock)
}
