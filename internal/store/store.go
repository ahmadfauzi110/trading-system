package store

import (
    "fmt"
    "sort"
    "sync"
    "time"

    "trading-system/internal/domain"
)

type Store struct {
    mu        sync.RWMutex
    orders    map[string]*domain.Order
    trades    []*domain.Trade
    tickers   map[string]*domain.Ticker
    orderSeq  int64
    tradeSeq  int64
}

func NewStore() *Store {
    return &Store{
        orders:  make(map[string]*domain.Order),
        tickers: make(map[string]*domain.Ticker),
        trades:  make([]*domain.Trade, 0, 128),
    }
}

func (s *Store) NextOrderID() string {
    s.orderSeq++
    return fmt.Sprintf("ORD-%d", s.orderSeq)
}

func (s *Store) NextTradeID() string {
    s.tradeSeq++
    return fmt.Sprintf("TRD-%d", s.tradeSeq)
}

func (s *Store) GetOrders(stock string, status string) []*domain.Order {
    s.mu.RLock()
    defer s.mu.RUnlock()

    list := make([]*domain.Order, 0)
    for _, order := range s.orders {
        if stock != "" && order.Stock != stock {
            continue
        }
        if status != "" && string(order.Status) != status {
            continue
        }
        list = append(list, order)
    }
    sort.Slice(list, func(i, j int) bool {
        return list[i].CreatedAt.Before(list[j].CreatedAt)
    })
    return list
}

func (s *Store) GetTrades(stock string, limit int) []*domain.Trade {
    s.mu.RLock()
    defer s.mu.RUnlock()

    list := make([]*domain.Trade, 0)
    for _, trade := range s.trades {
        if stock != "" && trade.Stock != stock {
            continue
        }
        list = append(list, trade)
    }
    if limit <= 0 || limit >= len(list) {
        return list
    }
    start := len(list) - limit
    return list[start:]
}

func (s *Store) GetSnapshot(stock string) domain.MarketSnapshot {
    s.mu.RLock()
    defer s.mu.RUnlock()

    var ticker *domain.Ticker
    if t, ok := s.tickers[stock]; ok {
        ticker = &domain.Ticker{
            Stock:     t.Stock,
            Price:     t.Price,
            Change:    t.Change,
            Volume:    t.Volume,
            UpdatedAt: t.UpdatedAt,
        }
    }

    bids, asks := s.buildOrderBook(stock)
    trades := make([]*domain.Trade, 0, 20)
    for i := len(s.trades) - 1; i >= 0 && len(trades) < 20; i-- {
        if stock == "" || s.trades[i].Stock == stock {
            trades = append(trades, s.trades[i])
        }
    }
    for i, j := 0, len(trades)-1; i < j; i, j = i+1, j-1 {
        trades[i], trades[j] = trades[j], trades[i]
    }

    return domain.MarketSnapshot{
        Ticker:      ticker,
        BidBook:     bids,
        AskBook:     asks,
        RecentTrades: trades,
    }
}

func (s *Store) UpdateTicker(stock string, price float64, volumeDelta int64) {
    s.mu.Lock()
    defer s.mu.Unlock()

    now := time.Now().UTC()
    ticker, ok := s.tickers[stock]
    if !ok {
        ticker = &domain.Ticker{Stock: stock, Price: price, UpdatedAt: now}
        s.tickers[stock] = ticker
    }
    change := price - ticker.Price
    ticker.Price = price
    ticker.Change = change
    ticker.Volume += volumeDelta
    ticker.UpdatedAt = now
}

func (s *Store) MatchOrder(order *domain.Order) ([]*domain.Trade, error) {
    s.mu.Lock()
    defer s.mu.Unlock()

    order.ID = s.NextOrderID()
    order.CreatedAt = time.Now().UTC()
    order.Status = domain.OrderStatusOpen

    opposite := s.getOpenOrders(order.Stock, oppositeSide(order.Side))
    if len(opposite) == 0 {
        s.orders[order.ID] = order
        return nil, nil
    }

    sortOrders(opposite, oppositeSide(order.Side))

    remaining := order.Quantity
    trades := make([]*domain.Trade, 0)

    for _, candidate := range opposite {
        if remaining <= 0 {
            break
        }
        if !priceMatches(order, candidate) {
            continue
        }

        available := candidate.Quantity - candidate.Filled
        if available <= 0 {
            continue
        }

        traded := minInt64(remaining, available)
        price := matchPrice(order, candidate)

        trade := &domain.Trade{
            ID:        s.NextTradeID(),
            Stock:     order.Stock,
            Price:     price,
            Quantity:  traded,
            BuyOrder:  order.ID,
            SellOrder: candidate.ID,
            CreatedAt: time.Now().UTC(),
        }
        if order.Side == domain.SellSide {
            trade.BuyOrder = candidate.ID
            trade.SellOrder = order.ID
        }

        candidate.Filled += traded
        if candidate.Filled >= candidate.Quantity {
            candidate.Status = domain.OrderStatusFilled
        } else {
            candidate.Status = domain.OrderStatusPartial
        }

        remaining -= traded
        trades = append(trades, trade)
        s.trades = append(s.trades, trade)
        s.saveTickerAfterTrade(trade)
    }

    order.Filled = order.Quantity - remaining
    if order.Filled == 0 {
        order.Status = domain.OrderStatusOpen
    } else if order.Filled < order.Quantity {
        order.Status = domain.OrderStatusPartial
    } else {
        order.Status = domain.OrderStatusFilled
    }

    if order.Status != domain.OrderStatusFilled {
        s.orders[order.ID] = order
    }

    if len(trades) > 0 && order.Status == domain.OrderStatusFilled {
        s.orders[order.ID] = order
    }

    return trades, nil
}

func (s *Store) buildOrderBook(stock string) ([]domain.OrderBookEntry, []domain.OrderBookEntry) {
    bids := make(map[float64]int64)
    asks := make(map[float64]int64)

    for _, order := range s.orders {
        if order.Stock != stock {
            continue
        }
        if order.Status == domain.OrderStatusFilled {
            continue
        }
        remaining := order.Quantity - order.Filled
        if remaining <= 0 {
            continue
        }
        if order.Side == domain.BuySide {
            bids[order.Price] += remaining
        } else if order.Side == domain.SellSide {
            asks[order.Price] += remaining
        }
    }

    bidList := make([]domain.OrderBookEntry, 0, len(bids))
    askList := make([]domain.OrderBookEntry, 0, len(asks))

    for price, qty := range bids {
        bidList = append(bidList, domain.OrderBookEntry{Price: price, Quantity: qty})
    }
    for price, qty := range asks {
        askList = append(askList, domain.OrderBookEntry{Price: price, Quantity: qty})
    }

    sort.Slice(bidList, func(i, j int) bool { return bidList[i].Price > bidList[j].Price })
    sort.Slice(askList, func(i, j int) bool { return askList[i].Price < askList[j].Price })

    if len(bidList) > 10 {
        bidList = bidList[:10]
    }
    if len(askList) > 10 {
        askList = askList[:10]
    }
    return bidList, askList
}

func (s *Store) getOpenOrders(stock string, side domain.OrderSide) []*domain.Order {
    list := make([]*domain.Order, 0)
    for _, order := range s.orders {
        if order.Stock != stock || order.Side != side {
            continue
        }
        if order.Status == domain.OrderStatusFilled {
            continue
        }
        if order.Quantity-order.Filled <= 0 {
            continue
        }
        list = append(list, order)
    }
    return list
}

func (s *Store) saveTickerAfterTrade(trade *domain.Trade) {
    ticker, ok := s.tickers[trade.Stock]
    if !ok {
        ticker = &domain.Ticker{Stock: trade.Stock, Price: trade.Price, Volume: trade.Quantity, UpdatedAt: trade.CreatedAt}
        s.tickers[trade.Stock] = ticker
        return
    }
    ticker.Change = trade.Price - ticker.Price
    ticker.Price = trade.Price
    ticker.Volume += trade.Quantity
    ticker.UpdatedAt = trade.CreatedAt
}

func sortOrders(orders []*domain.Order, side domain.OrderSide) {
    sort.Slice(orders, func(i, j int) bool {
        if side == domain.BuySide {
            if orders[i].Price == orders[j].Price {
                return orders[i].CreatedAt.Before(orders[j].CreatedAt)
            }
            return orders[i].Price > orders[j].Price
        }
        if orders[i].Price == orders[j].Price {
            return orders[i].CreatedAt.Before(orders[j].CreatedAt)
        }
        return orders[i].Price < orders[j].Price
    })
}

func priceMatches(order, candidate *domain.Order) bool {
    if order.Side == domain.BuySide {
        return candidate.Price <= order.Price
    }
    return candidate.Price >= order.Price
}

func matchPrice(order, candidate *domain.Order) float64 {
    if order.Side == domain.BuySide {
        return candidate.Price
    }
    return candidate.Price
}

func oppositeSide(side domain.OrderSide) domain.OrderSide {
    if side == domain.BuySide {
        return domain.SellSide
    }
    return domain.BuySide
}

func minInt64(a, b int64) int64 {
    if a < b {
        return a
    }
    return b
}
