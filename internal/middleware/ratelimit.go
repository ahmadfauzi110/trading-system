package middleware

import (
    "bufio"
    "log"
    "net"
    "net/http"
    "strconv"
    "sync"
    "time"

    "trading-system/internal/monitoring"
)

type RateLimiter struct {
    mu      sync.Mutex
    clients map[string]*tokenBucket
    rate    float64
    burst   float64
}

type tokenBucket struct {
    tokens   float64
    lastTime time.Time
}

func NewRateLimiter(rps float64, burst int) *RateLimiter {
    return &RateLimiter{
        clients: make(map[string]*tokenBucket),
        rate:    rps,
        burst:   float64(burst),
    }
}

func (rl *RateLimiter) Allow(ip string) bool {
    rl.mu.Lock()
    defer rl.mu.Unlock()

    now := time.Now()
    bucket, ok := rl.clients[ip]
    if !ok {
        bucket = &tokenBucket{tokens: rl.burst, lastTime: now}
        rl.clients[ip] = bucket
    }
    elapsed := now.Sub(bucket.lastTime).Seconds()
    bucket.tokens += elapsed * rl.rate
    if bucket.tokens > rl.burst {
        bucket.tokens = rl.burst
    }
    bucket.lastTime = now

    if bucket.tokens < 1 {
        return false
    }
    bucket.tokens -= 1
    return true
}

func getIP(r *http.Request) string {
    if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
        if ip, _, err := net.SplitHostPort(xff); err == nil {
            return ip
        }
        return xff
    }
    ip, _, err := net.SplitHostPort(r.RemoteAddr)
    if err != nil {
        return r.RemoteAddr
    }
    return ip
}

func RateLimitMiddleware(rl *RateLimiter, next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if !rl.Allow(getIP(r)) {
            w.Header().Set("Content-Type", "application/json")
            w.WriteHeader(http.StatusTooManyRequests)
            _, _ = w.Write([]byte(`{"error":"rate limit exceeded"}`))
            return
        }
        next.ServeHTTP(w, r)
    })
}

func LoggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        lrw := &loggingResponseWriter{ResponseWriter: w, status: http.StatusOK}
        next.ServeHTTP(lrw, r)
        duration := time.Since(start)
        log.Printf("%s %s %d %s", r.Method, r.URL.Path, lrw.status, duration)
        monitoring.RequestCount.WithLabelValues(r.Method, r.URL.Path, strconv.Itoa(lrw.status)).Inc()
    })
}

type loggingResponseWriter struct {
    http.ResponseWriter
    status      int
    wroteHeader bool
}

func (w *loggingResponseWriter) WriteHeader(status int) {
    if w.wroteHeader {
        return
    }
    w.status = status
    w.wroteHeader = true
    w.ResponseWriter.WriteHeader(status)
}

func (w *loggingResponseWriter) Write(b []byte) (int, error) {
    if !w.wroteHeader {
        w.WriteHeader(http.StatusOK)
    }
    return w.ResponseWriter.Write(b)
}

func (w *loggingResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
    hj, ok := w.ResponseWriter.(http.Hijacker)
    if !ok {
        return nil, nil, http.ErrNotSupported
    }
    return hj.Hijack()
}

func (w *loggingResponseWriter) Flush() {
    if f, ok := w.ResponseWriter.(http.Flusher); ok {
        f.Flush()
    }
}

func (w *loggingResponseWriter) CloseNotify() <-chan bool {
    if cn, ok := w.ResponseWriter.(http.CloseNotifier); ok {
        return cn.CloseNotify()
    }
    return nil
}
