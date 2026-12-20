package main

import (
    "context"
    "encoding/json"
    "errors"
    "log"
    "net/http"
    "os/signal"
    "syscall"
    "time"
)

func routes() http.Handler {
    mux := http.NewServeMux()
    mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type","application/json")
        json.NewEncoder(w).Encode(map[string]string{"status":"ok"})
    })
    return mux
}

func main() {
    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
    defer stop()
    srv := &http.Server{Addr:"127.0.0.1:8080", Handler:routes(),
        ReadTimeout:5*time.Second, WriteTimeout:10*time.Second, IdleTimeout:time.Minute}
    go func() {
        if err := srv.ListenAndServe(); !errors.Is(err,http.ErrServerClosed) {
            log.Fatal(err)
        }
    }()
    <-ctx.Done()
    deadline, cancel := context.WithTimeout(context.Background(),10*time.Second)
    defer cancel()
    if err := srv.Shutdown(deadline); err != nil { log.Print(err) }
}
