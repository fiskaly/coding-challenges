package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

var (
	db       *sql.DB
	tracer   = otel.Tracer("ledger")
	appended atomic.Int64
)

func main() {
	dsn := env("DATABASE_URL", "postgres://ledger:ledger@postgres:5432/ledger?sslmode=disable")
	var err error
	db, err = sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(5)

	if err := setupTracing(); err != nil {
		log.Printf("tracing disabled: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /append", handleAppend)
	mux.HandleFunc("GET /count", handleCount)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })

	srv := &http.Server{Addr: ":8080", Handler: mux}
	log.Printf("ledger listening on :8080")
	log.Fatal(srv.ListenAndServe())
}

// handleAppend signs the entry and writes it.
func handleAppend(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracer.Start(r.Context(), "append")
	defer span.End()

	var body struct {
		Value string `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		span.SetAttributes(attribute.Bool("error", true))
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		return
	}
	defer tx.Rollback()

	if err := signEntry(ctx, body.Value); err != nil {
		log.Printf("signing failed: %v", err)
		span.SetAttributes(attribute.String("error", err.Error()))
		http.Error(w, "signing failed", http.StatusServiceUnavailable)
		return
	}

	if _, err := tx.ExecContext(ctx, "INSERT INTO entries(value) VALUES ($1)", body.Value); err != nil {
		log.Printf("write failed: %v", err)
		http.Error(w, "write failed", http.StatusInternalServerError)
		return
	}
	if err := tx.Commit(); err != nil {
		log.Printf("commit failed: %v", err)
		http.Error(w, "commit failed", http.StatusInternalServerError)
		return
	}

	appended.Add(1)
	span.SetAttributes(attribute.Bool("committed", true))
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]int64{"appended": appended.Load()})
}

// signEntry calls the signing service, retrying once on a transient failure.
func signEntry(ctx context.Context, value string) error {
	ctx, span := tracer.Start(ctx, "sign")
	defer span.End()

	var last error
	for attempt := 1; attempt <= 2; attempt++ {
		if last = callSigner(ctx, value); last == nil {
			return nil
		}
		select {
		case <-time.After(200 * time.Millisecond):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return last
}

// callSigner signs one entry remotely.
func callSigner(ctx context.Context, value string) error {
	_, span := tracer.Start(ctx, "signer.request")
	defer span.End()

	time.Sleep(900 * time.Millisecond)

	if len(value)%4 == 0 {
		return errors.New("signer: transient failure")
	}
	return nil
}

func handleCount(w http.ResponseWriter, r *http.Request) {
	var n int64
	if err := db.QueryRowContext(r.Context(), "SELECT count(*) FROM entries").Scan(&n); err != nil {
		http.Error(w, "read failed", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]int64{"entries": n})
}

func setupTracing() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	exp, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpoint(env("OTEL_EXPORTER_OTLP_ENDPOINT", "otel-collector:4317")),
		otlptracegrpc.WithInsecure(),
	)
	if err != nil {
		return err
	}

	res := resource.NewWithAttributes(
		"https://opentelemetry.io/schemas/1.24.0",
		attribute.String("service.name", "ledger"),
		attribute.String("deployment.environment", "challenge"),
	)

	otel.SetTracerProvider(sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(res),
	))
	return nil
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
