package ws

import (
    "encoding/json"
    "log"
    "net/http"
    "sync"
    "time"

    "github.com/gorilla/websocket"
    "trading-system/internal/auth"
    "trading-system/internal/domain"
)

const maxMessageSize = 512

var upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,
    WriteBufferSize: 1024,
    CheckOrigin: func(r *http.Request) bool {
        return true
    },
}

type subRequest struct {
    client  *Client
    channel string
    stock   string
}

type Hub struct {
    register   chan *Client
    unregister chan *Client
    subscribe   chan subRequest
    unsubscribe chan subRequest
    broadcast  chan *domain.WSEvent
    clients    map[*Client]bool
    subs       map[string]map[*Client]bool
    mu         sync.RWMutex
}

type Client struct {
    hub   *Hub
    conn  *websocket.Conn
    send  chan []byte
    alive bool
}

func NewHub() *Hub {
    return &Hub{
        register:    make(chan *Client),
        unregister:  make(chan *Client),
        subscribe:   make(chan subRequest),
        unsubscribe: make(chan subRequest),
        broadcast:   make(chan *domain.WSEvent, 256),
        clients:     make(map[*Client]bool),
        subs:        make(map[string]map[*Client]bool),
    }
}

func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.mu.Lock()
            h.clients[client] = true
            h.mu.Unlock()
        case client := <-h.unregister:
            h.mu.Lock()
            if _, ok := h.clients[client]; ok {
                delete(h.clients, client)
            }
            for key := range h.subs {
                delete(h.subs[key], client)
            }
            h.mu.Unlock()
            client.conn.Close()
        case req := <-h.subscribe:
            key := subscriptionKey(req.channel, req.stock)
            h.mu.Lock()
            if _, ok := h.subs[key]; !ok {
                h.subs[key] = make(map[*Client]bool)
            }
            h.subs[key][req.client] = true
            h.mu.Unlock()
        case req := <-h.unsubscribe:
            key := subscriptionKey(req.channel, req.stock)
            h.mu.Lock()
            if subs, ok := h.subs[key]; ok {
                delete(subs, req.client)
            }
            h.mu.Unlock()
        case event := <-h.broadcast:
            key := subscriptionKey(event.Channel, event.Stock)
            h.mu.RLock()
            targets := h.subs[key]
            h.mu.RUnlock()
            if len(targets) == 0 {
                continue
            }
            data, err := marshalEvent(event)
            if err != nil {
                log.Println("failed to marshal event:", err)
                continue
            }
            for client := range targets {
                select {
                case client.send <- data:
                default:
                }
            }
        }
    }
}

func (h *Hub) Broadcast(event *domain.WSEvent) {
    select {
    case h.broadcast <- event:
    default:
    }
}

func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request, jwtSecret string) {
    token := auth.ExtractBearerToken(r)
    if token == "" {
        token = r.URL.Query().Get("token")
    }
    if _, err := auth.ValidateToken(token, jwtSecret); err != nil {
        log.Printf("ws auth failed: token present=%t err=%v", token != "", err)
        http.Error(w, "unauthorized", http.StatusUnauthorized)
        return
    }

    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Printf("websocket upgrade failed: %v", err)
        http.Error(w, "websocket upgrade failed", http.StatusBadRequest)
        return
    }
    client := &Client{hub: h, conn: conn, send: make(chan []byte, 256), alive: true}
    h.register <- client

    go client.writePump()
    client.readPump()
}

func (c *Client) readPump() {
    defer func() {
        c.hub.unregister <- c
    }()
    c.conn.SetReadLimit(maxMessageSize)
    for {
        var cmd domain.WSCommand
        if err := c.conn.ReadJSON(&cmd); err != nil {
            break
        }
        switch cmd.Action {
        case "subscribe":
            c.hub.subscribe <- subRequest{client: c, channel: cmd.Channel, stock: cmd.Stock}
        case "unsubscribe":
            c.hub.unsubscribe <- subRequest{client: c, channel: cmd.Channel, stock: cmd.Stock}
        }
    }
}

func (c *Client) writePump() {
    ticker := time.NewTicker(30 * time.Second)
    defer func() {
        ticker.Stop()
        c.conn.Close()
    }()
    for {
        select {
        case message, ok := <-c.send:
            if !ok {
                c.conn.WriteMessage(websocket.CloseMessage, []byte{})
                return
            }
            c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
            if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
                return
            }
        case <-ticker.C:
            c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
            if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
                return
            }
        }
    }
}

func (h *Hub) PublishExternal(channel string, payload string) {
    var event domain.WSEvent
    if err := json.Unmarshal([]byte(payload), &event); err != nil {
        log.Printf("failed to parse external event: %v", err)
        return
    }
    h.Broadcast(&event)
}

func subscriptionKey(channel, stock string) string {
    return channel + ":" + stock
}

func marshalEvent(event *domain.WSEvent) ([]byte, error) {
    return jsonMarshal(event)
}

func jsonMarshal(v interface{}) ([]byte, error) {
    return json.Marshal(v)
}
