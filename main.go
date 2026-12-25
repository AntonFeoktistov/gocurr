package main

import (
	"context"
	"errors"
	"gocurr/database"
	"gocurr/handlers"
	"gocurr/repository"
	"gocurr/service"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/shopspring/decimal"
)

func main() {
	decimal.MarshalJSONWithoutQuotes = true

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./database/currdb.sqlite"
	}
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	db, err := database.InitDB(dbPath)
	if err != nil {
		slog.Error("не удалось инициализировать БД", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	mux := http.NewServeMux()

	badRequest := func(msg string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			handlers.WriteJSONError(w, http.StatusBadRequest, msg)
		}
	}

	currencyRepo := repository.NewCurrencyRepo(db)
	currencyService := service.NewCurrencyService(currencyRepo)
	currencyHandler := handlers.NewCurrencyHandler(currencyService)

	mux.HandleFunc("GET /currencies", currencyHandler.List)
	mux.HandleFunc("GET /currency/{code}", currencyHandler.GetByCode)
	mux.HandleFunc("POST /currencies", currencyHandler.Create)
	mux.HandleFunc("GET /currency/", badRequest("Код валюты отсутствует в адресе"))

	exchangeRepo := repository.NewExchangeRepo(db)
	exchangeService := service.NewExchangeService(exchangeRepo, currencyRepo)
	exchangeHandler := handlers.NewExchangeHandler(exchangeService)

	mux.HandleFunc("POST /exchangeRates", exchangeHandler.Create)
	mux.HandleFunc("GET /exchangeRates", exchangeHandler.List)
	mux.HandleFunc("GET /exchangeRate/{codes}", exchangeHandler.GetByCodes)
	mux.HandleFunc("PATCH /exchangeRate/{codes}", exchangeHandler.Update)
	mux.HandleFunc("GET /exchangeRate/", badRequest("Коды валют отсутствуют в адресе"))

	convertService := service.NewConvertService(exchangeService)
	convertHandler := handlers.NewConvertHandler(convertService)
	mux.HandleFunc("GET /exchange", convertHandler.Convert)

	fileServer := http.FileServer(http.Dir("./web"))
	mux.Handle("GET /", fileServer)

	srv := &http.Server{
		Addr:              addr,
		Handler:           loggingMiddleware(mux),
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		ReadHeaderTimeout: 2 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("server started", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errCh:
		slog.Error("server error", "err", err)
		return
	case <-quit:
		slog.Info("shutting down...")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("shutdown error", "err", err)
	} else {
		slog.Info("server stopped gracefully")
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start),
		)
	})
}
