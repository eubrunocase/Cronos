package main

import (
	"log"

	"github.com/eubrunocase/cronos/api-core/config"
	"github.com/eubrunocase/cronos/api-core/internal/infra/database"
	httpinfra "github.com/eubrunocase/cronos/api-core/internal/infra/http"
	"github.com/eubrunocase/cronos/api-core/internal/infra/http/handler"
	"github.com/eubrunocase/cronos/api-core/internal/infra/messaging"
	"github.com/eubrunocase/cronos/api-core/internal/usecase"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}
	log.Println("config loaded")

	pool, err := database.NewPool(cfg.Database)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()
	log.Println("database connected")

	publisher, err := messaging.NewRabbitMQPublisher(cfg.RabbitMQ)
	if err != nil {
		log.Fatalf("failed to connect to rabbitmq: %v", err)
	}
	defer publisher.Close()
	log.Println("rabbitmq connected")

	repo := database.NewTransactionRepository(pool)
	createTx := usecase.NewCreateTransaction(repo, publisher)
	txHandler := handler.NewTransactionHandler(createTx, repo)
	router := httpinfra.NewRouter(txHandler)

	log.Printf("api-core running on port %s", cfg.AppPort)
	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
