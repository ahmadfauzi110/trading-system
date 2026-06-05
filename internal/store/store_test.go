package store

import (
    "testing"

    "trading-system/internal/domain"
)

func TestMatchOrderPartialFill(t *testing.T) {
    s := NewStore()
    sell := &domain.Order{Stock: "AAPL", Side: domain.SellSide, Price: 100, Quantity: 10}
    _, err := s.MatchOrder(sell)
    if err != nil {
        t.Fatal(err)
    }

    buy := &domain.Order{Stock: "AAPL", Side: domain.BuySide, Price: 100, Quantity: 5}
    trades, err := s.MatchOrder(buy)
    if err != nil {
        t.Fatal(err)
    }
    if len(trades) != 1 {
        t.Fatalf("expected 1 trade, got %d", len(trades))
    }
    if trades[0].Quantity != 5 {
        t.Fatalf("expected trade quantity 5, got %d", trades[0].Quantity)
    }
    if trades[0].Price != 100 {
        t.Fatalf("expected price 100, got %f", trades[0].Price)
    }
}

func TestGetSnapshotIncludesTicker(t *testing.T) {
    s := NewStore()
    s.UpdateTicker("AAPL", 120.5, 0)
    snapshot := s.GetSnapshot("AAPL")
    if snapshot.Ticker == nil {
        t.Fatal("expected ticker in snapshot")
    }
    if snapshot.Ticker.Price != 120.5 {
        t.Fatalf("expected price 120.5, got %f", snapshot.Ticker.Price)
    }
}

func TestGetTradesAfterMatchingOrders(t *testing.T) {
    s := NewStore()

    buy := &domain.Order{Stock: "AAPL", Side: domain.BuySide, Price: 100, Quantity: 10}
    _, err := s.MatchOrder(buy)
    if err != nil {
        t.Fatal(err)
    }

    sell := &domain.Order{Stock: "AAPL", Side: domain.SellSide, Price: 100, Quantity: 10}
    trades, err := s.MatchOrder(sell)
    if err != nil {
        t.Fatal(err)
    }
    if len(trades) != 1 {
        t.Fatalf("expected 1 trade, got %d", len(trades))
    }

    persisted := s.GetTrades("AAPL", 20)
    if len(persisted) != 1 {
        t.Fatalf("expected 1 persisted trade, got %d", len(persisted))
    }
    if persisted[0].Quantity != 10 {
        t.Fatalf("expected persisted trade quantity 10, got %d", persisted[0].Quantity)
    }
}
