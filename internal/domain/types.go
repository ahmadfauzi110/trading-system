package domain

import "time"

type OrderSide string

type OrderStatus string

const (
    BuySide  OrderSide = "BUY"
    SellSide OrderSide = "SELL"

    OrderStatusOpen    OrderStatus = "OPEN"
    OrderStatusPartial OrderStatus = "PARTIAL"
    OrderStatusFilled  OrderStatus = "FILLED"
)

type Order struct {
    ID        string      `json:"id"`
    Stock     string      `json:"stock"`
    Side      OrderSide   `json:"side"`
    Price     float64     `json:"price"`
    Quantity  int64       `json:"quantity"`
    Filled    int64       `json:"filled"`
    Status    OrderStatus `json:"status"`
    CreatedAt time.Time   `json:"created_at"`
}

type Trade struct {
    ID        string    `json:"id"`
    Stock     string    `json:"stock"`
    Price     float64   `json:"price"`
    Quantity  int64     `json:"quantity"`
    BuyOrder  string    `json:"buy_order_id"`
    SellOrder string    `json:"sell_order_id"`
    CreatedAt time.Time `json:"created_at"`
}

type Ticker struct {
    Stock     string    `json:"stock"`
    Price     float64   `json:"price"`
    Change    float64   `json:"change"`
    Volume    int64     `json:"volume"`
    UpdatedAt time.Time `json:"updated_at"`
}

type OrderBookEntry struct {
    Price    float64 `json:"price"`
    Quantity int64   `json:"quantity"`
}

type MarketSnapshot struct {
    Ticker      *Ticker           `json:"ticker"`
    BidBook     []OrderBookEntry  `json:"bid_book"`
    AskBook     []OrderBookEntry  `json:"ask_book"`
    RecentTrades []*Trade         `json:"recent_trades"`
}

type WSEvent struct {
    Type    string      `json:"type"`
    Channel string      `json:"channel"`
    Stock   string      `json:"stock,omitempty"`
    Payload interface{} `json:"payload,omitempty"`
}

type WSCommand struct {
    Action  string `json:"action"`
    Channel string `json:"channel"`
    Stock   string `json:"stock"`
}
