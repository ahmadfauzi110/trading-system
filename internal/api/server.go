package api

import (
    "net/http"

    "trading-system/internal/usecase"
    "trading-system/internal/ws"
)

func NewServerWithUsecase(tradeUsecase usecase.TradingUsecase, hub *ws.Hub, jwtSecret string) http.Handler {
    handler := NewHandler(tradeUsecase, hub, jwtSecret)
    router := NewRouter(handler)
    return router.Router()
}
