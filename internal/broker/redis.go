package broker

import (
    "context"
    "encoding/json"
    "fmt"

    "github.com/redis/go-redis/v9"
    "trading-system/internal/domain"
)

type RedisPublisher struct {
    client *redis.Client
    ctx    context.Context
}

func NewRedisPublisher(addr string) (*RedisPublisher, error) {
    ctx := context.Background()
    client := redis.NewClient(&redis.Options{Addr: addr})
    if err := client.Ping(ctx).Err(); err != nil {
        return nil, fmt.Errorf("redis ping failed: %w", err)
    }
    return &RedisPublisher{client: client, ctx: ctx}, nil
}

func (r *RedisPublisher) PublishOrder(order *domain.Order) {
    r.publish("market.order", domain.WSEvent{Type: "event", Channel: "market.order", Stock: order.Stock, Payload: order})
}

func (r *RedisPublisher) PublishTrade(trade *domain.Trade) {
    r.publish("market.trade", domain.WSEvent{Type: "event", Channel: "market.trade", Stock: trade.Stock, Payload: trade})
}

func (r *RedisPublisher) PublishTicker(ticker *domain.Ticker) {
    r.publish("market.ticker", domain.WSEvent{Type: "event", Channel: "market.ticker", Stock: ticker.Stock, Payload: ticker})
}

func (r *RedisPublisher) publish(channel string, payload interface{}) {
    data, err := json.Marshal(payload)
    if err != nil {
        return
    }
    _ = r.client.Publish(r.ctx, channel, data).Err()
}

func StartRedisSubscriber(addr string, hub SubscriberHub, channels ...string) error {
    ctx := context.Background()
    client := redis.NewClient(&redis.Options{Addr: addr})
    if err := client.Ping(ctx).Err(); err != nil {
        return fmt.Errorf("redis ping failed: %w", err)
    }

    if len(channels) == 0 {
        channels = []string{"market.ticker", "market.trade"}
    }
    pubsub := client.Subscribe(ctx, channels...)
    go func() {
        ch := pubsub.Channel()
        for msg := range ch {
            hub.PublishExternal(msg.Channel, msg.Payload)
        }
    }()
    return nil
}

type SubscriberHub interface {
    PublishExternal(channel string, payload string)
}
