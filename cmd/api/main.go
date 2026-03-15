package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fabiankaraben/go-core-banking-api/internal/application/usecases"
	"github.com/fabiankaraben/go-core-banking-api/internal/infrastructure/cache"
	"github.com/fabiankaraben/go-core-banking-api/internal/infrastructure/config"
	httpinfra "github.com/fabiankaraben/go-core-banking-api/internal/infrastructure/http"
	"github.com/fabiankaraben/go-core-banking-api/internal/infrastructure/messaging"
	"github.com/fabiankaraben/go-core-banking-api/internal/infrastructure/persistence"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("loading config: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// --- Database ---
	pool, err := pgxpool.New(ctx, cfg.Database.DSN)
	if err != nil {
		log.Fatalf("creating pgx pool: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("pinging database: %v", err)
	}

	// Run migrations
	migrationsURL := "file://migrations"
	if v := os.Getenv("MIGRATIONS_PATH"); v != "" {
		migrationsURL = "file://" + v
	}
	m, err := migrate.New(migrationsURL, cfg.Database.MigrateURL)
	if err != nil {
		log.Fatalf("creating migrator: %v", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("running migrations: %v", err)
	}
	log.Println("Database migrations applied")

	// --- Redis ---
	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Fatalf("pinging redis: %v", err)
	}
	defer redisClient.Close()

	// --- RabbitMQ ---
	amqpConn, err := amqp.Dial(cfg.RabbitMQ.URL)
	if err != nil {
		log.Fatalf("connecting to rabbitmq: %v", err)
	}
	defer amqpConn.Close()

	amqpCh, err := amqpConn.Channel()
	if err != nil {
		log.Fatalf("opening rabbitmq channel: %v", err)
	}
	defer amqpCh.Close()

	if err := messaging.SetupTopology(amqpCh); err != nil {
		log.Fatalf("setting up rabbitmq topology: %v", err)
	}

	publisher, err := messaging.NewAmqpPublisher(amqpConn)
	if err != nil {
		log.Fatalf("creating amqp publisher: %v", err)
	}
	defer publisher.Close()

	// --- Repositories ---
	accountRepo := persistence.NewPgxAccountRepository(pool)
	outboxRepo := persistence.NewPgxOutboxRepository(pool)
	uow := persistence.NewPgxUnitOfWork(pool)
	idempotencyStore := cache.NewRedisIdempotencyStore(redisClient)

	// --- Outbox Poller ---
	poller := messaging.NewOutboxPoller(outboxRepo, publisher, 5*time.Second)
	go poller.Start(ctx)

	// --- Message Consumers ---
	consumerCh, err := amqpConn.Channel()
	if err != nil {
		log.Fatalf("opening consumer channel: %v", err)
	}
	defer consumerCh.Close()

	if err := messaging.StartConsumer(ctx, consumerCh, messaging.NotificationQueue, messaging.NotificationHandler); err != nil {
		log.Fatalf("starting notification consumer: %v", err)
	}
	if err := messaging.StartConsumer(ctx, consumerCh, messaging.FraudCheckQueue, messaging.FraudCheckHandler); err != nil {
		log.Fatalf("starting fraud-check consumer: %v", err)
	}

	// --- Use Cases ---
	createAccountUC := usecases.NewCreateAccountUseCase(accountRepo)
	getAccountUC := usecases.NewGetAccountUseCase(accountRepo)
	transferUC := usecases.NewTransferUseCase(uow, idempotencyStore)

	// --- HTTP Router ---
	accountHandler := httpinfra.NewAccountHandler(createAccountUC, getAccountUC)
	transferHandler := httpinfra.NewTransferHandler(transferUC)
	router := httpinfra.NewRouter(accountHandler, transferHandler)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("Server listening on :%s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-quit
	log.Println("Shutting down server...")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}
	log.Println("Server stopped")
}
