package api

import (
    "encoding/json"
    "net/http"
    "strconv"
    "strings"

    "trading-system/internal/auth"
    "trading-system/internal/domain"
    "trading-system/internal/usecase"
    "trading-system/internal/ws"
)

type Handler struct {
    usecase   usecase.TradingUsecase
    hub       *ws.Hub
    jwtSecret string
}

type createOrderRequest struct {
    Stock    string  `json:"stock"`
    Side     string  `json:"side"`
    Price    float64 `json:"price"`
    Quantity int64   `json:"quantity"`
}

type createOrderResponse struct {
    Order  *domain.Order   `json:"order"`
    Trades []*domain.Trade `json:"trades,omitempty"`
}

type authTokenRequest struct {
    UserID   string `json:"user_id,omitempty"`
    Username string `json:"username,omitempty"`
}

type authTokenResponse struct {
    Token string `json:"token"`
}

func NewHandler(usecase usecase.TradingUsecase, hub *ws.Hub, jwtSecret string) *Handler {
    return &Handler{usecase: usecase, hub: hub, jwtSecret: jwtSecret}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    _, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (h *Handler) Orders(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodPost:
        h.CreateOrder(w, r)
    case http.MethodGet:
        h.ListOrders(w, r)
    default:
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
    }
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
    var req createOrderRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid body", http.StatusBadRequest)
        return
    }

    req.Stock = strings.ToUpper(strings.TrimSpace(req.Stock))
    req.Side = strings.ToUpper(strings.TrimSpace(req.Side))
    if req.Stock == "" || req.Quantity <= 0 || req.Price <= 0 || (req.Side != string(domain.BuySide) && req.Side != string(domain.SellSide)) {
        http.Error(w, "invalid order payload", http.StatusBadRequest)
        return
    }

    token := auth.ExtractBearerToken(r)
    if _, err := auth.ValidateToken(token, h.jwtSecret); err != nil {
        http.Error(w, "unauthorized", http.StatusUnauthorized)
        return
    }

    order := &domain.Order{
        Stock:    req.Stock,
        Side:     domain.OrderSide(req.Side),
        Price:    req.Price,
        Quantity: req.Quantity,
    }

    trades, err := h.usecase.CreateOrder(order)
    if err != nil {
        http.Error(w, "failed to create order", http.StatusInternalServerError)
        return
    }

    writeJSON(w, http.StatusCreated, createOrderResponse{Order: order, Trades: trades})
}

func (h *Handler) ListOrders(w http.ResponseWriter, r *http.Request) {
    stock := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("stock")))
    status := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("status")))
    orders := h.usecase.GetOrders(stock, status)
    writeJSON(w, http.StatusOK, orders)
}

func (h *Handler) Trades(w http.ResponseWriter, r *http.Request) {
    stock := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("stock")))
    limit := 20
    if q := r.URL.Query().Get("limit"); q != "" {
        if n, err := strconv.Atoi(q); err == nil && n > 0 {
            limit = n
        }
    }
    trades := h.usecase.GetTrades(stock, limit)
    writeJSON(w, http.StatusOK, trades)
}

func (h *Handler) MarketSnapshot(w http.ResponseWriter, r *http.Request) {
    stock := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("stock")))
    if stock == "" {
        http.Error(w, "stock query required", http.StatusBadRequest)
        return
    }
    snapshot := h.usecase.GetSnapshot(stock)
    writeJSON(w, http.StatusOK, snapshot)
}

func (h *Handler) WebSocket(w http.ResponseWriter, r *http.Request) {
    h.hub.ServeWS(w, r, h.jwtSecret)
}

func (h *Handler) AuthToken(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }

    var req authTokenRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid body", http.StatusBadRequest)
        return
    }
    if req.UserID == "" && req.Username == "" {
        http.Error(w, "user_id or username required", http.StatusBadRequest)
        return
    }

    userID := req.UserID
    if userID == "" {
        userID = req.Username
    }

    token, err := auth.GenerateToken(userID, h.jwtSecret)
    if err != nil {
        http.Error(w, "failed to generate token", http.StatusInternalServerError)
        return
    }

    writeJSON(w, http.StatusOK, authTokenResponse{Token: token})
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    _ = json.NewEncoder(w).Encode(v)
}
