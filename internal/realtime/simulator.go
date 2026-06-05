package realtime

import (
    "math/rand"
    "time"

    "trading-system/internal/broker"
    "trading-system/internal/domain"
    "trading-system/internal/store"
    "trading-system/internal/ws"
)

type Simulator struct {
    store  *store.Store
    hub    *ws.Hub
    broker broker.EventPublisher
    stocks []string
}

func NewSimulator(store *store.Store, hub *ws.Hub, broker broker.EventPublisher) *Simulator {
    return &Simulator{
        store:  store,
        hub:    hub,
        broker: broker,
        stocks: []string{"AAPL", "TSLA", "GOOG", "MSFT", "META"},
    }
}

func (s *Simulator) Start() {
    ticker := time.NewTicker(2 * time.Second)
    defer ticker.Stop()
    rand.Seed(time.Now().UnixNano())

    for range ticker.C {
        for _, stock := range s.stocks {
            s.simulate(stock)
        }
    }
}

func (s *Simulator) simulate(stock string) {
    snapshot := s.store.GetSnapshot(stock)
    base := 100.0 + float64(rand.Intn(200))
    if snapshot.Ticker != nil && snapshot.Ticker.Price > 0 {
        base = snapshot.Ticker.Price
    }

    delta := (rand.Float64() - 0.5) * 1.5
    price := base + delta
    if price < 1 {
        price = 1.0
    }
    s.store.UpdateTicker(stock, price, 0)
    ticker := s.store.GetSnapshot(stock).Ticker
    s.hub.Broadcast(&domain.WSEvent{Type: "event", Channel: "market.ticker", Stock: stock, Payload: ticker})
    s.broker.PublishTicker(ticker)
}
