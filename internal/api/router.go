package api

import (
    "net/http"

    "github.com/prometheus/client_golang/prometheus/promhttp"
)

type Router struct {
    handler *Handler
    mux     *http.ServeMux
}

func NewRouter(handler *Handler) *Router {
    r := &Router{
        handler: handler,
        mux:     http.NewServeMux(),
    }
    r.routes()
    return r
}

func (r *Router) Router() http.Handler {
    return r.mux
}

func (r *Router) routes() {
    r.mux.HandleFunc("/auth/token", r.handler.AuthToken)
    r.mux.HandleFunc("/orders", r.handler.Orders)
    r.mux.HandleFunc("/trades", r.handler.Trades)
    r.mux.HandleFunc("/market/snapshot", r.handler.MarketSnapshot)
    r.mux.HandleFunc("/ws", r.handler.WebSocket)
    r.mux.HandleFunc("/health", r.handler.Health)
    r.mux.Handle("/metrics", promhttp.Handler())
}
