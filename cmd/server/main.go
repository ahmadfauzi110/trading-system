package main

import (
    "log"
    "net/http"
    "os"
    "time"

    "github.com/joho/godotenv"
    "trading-system/internal/api"
    "trading-system/internal/auth"
    "trading-system/internal/broker"
    "trading-system/internal/middleware"
    "trading-system/internal/monitoring"
    "trading-system/internal/realtime"
    "trading-system/internal/store"
    "trading-system/internal/usecase"
    "trading-system/internal/ws"
)

func main() {
    if err := godotenv.Load(); err != nil {
        log.Printf(".env not loaded: %v", err)
    }

    store := store.NewStore()
    hub := ws.NewHub()

    jwtSecret := auth.GetJWTSecret()
    redisAddr := os.Getenv("REDIS_ADDR")
    natsURL := os.Getenv("NATS_URL")
    publishers := make([]broker.EventPublisher, 0)

    if redisAddr != "" {
        redisPub, err := broker.NewRedisPublisher(redisAddr)
        if err != nil {
            log.Fatal(err)
        }
        publishers = append(publishers, redisPub)
        go func() {
            if err := broker.StartRedisSubscriber(redisAddr, hub); err != nil {
                log.Printf("redis subscriber failed: %v", err)
            }
        }()
    }

    if natsURL != "" {
        natsPub, err := broker.NewNATSPublisher(natsURL)
        if err != nil {
            log.Fatal(err)
        }
        publishers = append(publishers, natsPub)
    }

    publisher := broker.NewPublisher(publishers...)
    monitoring.Register()
    go hub.Run()

    simulator := realtime.NewSimulator(store, hub, publisher)
    go simulator.Start()

    tradeUsecase := usecase.NewTradingUsecase(store, hub, publisher)
    server := api.NewServerWithUsecase(tradeUsecase, hub, jwtSecret)
    rateLimiter := middleware.NewRateLimiter(5, 20)
    handler := middleware.LoggingMiddleware(middleware.RateLimitMiddleware(rateLimiter, server))

    addr := ":8080"
    log.Printf("server listening on %s", addr)
    srv := &http.Server{
        Addr:         addr,
        Handler:      handler,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
    }

    if err := srv.ListenAndServe(); err != nil {
        log.Fatal(err)
    }
}
