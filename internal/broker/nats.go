package broker

import (
    "encoding/json"
    "fmt"

    "github.com/nats-io/nats.go"
    "trading-system/internal/domain"
)

type NATSPublisher struct {
    conn *nats.Conn
}

func NewNATSPublisher(url string) (*NATSPublisher, error) {
    conn, err := nats.Connect(url)
    if err != nil {
        return nil, fmt.Errorf("nats connect failed: %w", err)
    }
    return &NATSPublisher{conn: conn}, nil
}

func (n *NATSPublisher) PublishOrder(order *domain.Order) {
    n.publish("market.order", domain.WSEvent{Type: "event", Channel: "market.order", Stock: order.Stock, Payload: order})
}

func (n *NATSPublisher) PublishTrade(trade *domain.Trade) {
    n.publish("market.trade", domain.WSEvent{Type: "event", Channel: "market.trade", Stock: trade.Stock, Payload: trade})
}

func (n *NATSPublisher) PublishTicker(ticker *domain.Ticker) {
    n.publish("market.ticker", domain.WSEvent{Type: "event", Channel: "market.ticker", Stock: ticker.Stock, Payload: ticker})
}

func (n *NATSPublisher) publish(subject string, payload interface{}) {
    data, err := json.Marshal(payload)
    if err != nil {
        return
    }
    _ = n.conn.Publish(subject, data)
}
