package monitoring

import (
    "github.com/prometheus/client_golang/prometheus"
)

var (
    RequestCount = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "trading_system_http_requests_total",
            Help: "Total number of HTTP requests received.",
        },
        []string{"method", "path", "status"},
    )
    OrderCount = prometheus.NewCounter(
        prometheus.CounterOpts{
            Name: "trading_system_orders_total",
            Help: "Total number of created order requests.",
        },
    )
    TradeCount = prometheus.NewCounter(
        prometheus.CounterOpts{
            Name: "trading_system_trades_total",
            Help: "Total number of trades executed.",
        },
    )
)

func Register() {
    prometheus.MustRegister(RequestCount)
    prometheus.MustRegister(OrderCount)
    prometheus.MustRegister(TradeCount)
}
