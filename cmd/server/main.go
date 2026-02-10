package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/workflow-service/internal/config"
	"github.com/workflow-service/internal/database"
	"github.com/workflow-service/internal/engine"
	grpcserver "github.com/workflow-service/internal/grpc"
	"github.com/workflow-service/internal/grpc/handler"
	"github.com/workflow-service/internal/repository"
)

func main() {
	log.Println("Starting Workflow Service...")

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := database.NewPostgresDB(cfg.Database.URL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("Connected to database")

	workflowRepo := repository.NewWorkflowRepository(db)
	markingRepo := repository.NewMarkingRepository(db)
	log.Println("Repositories initialized")

	eng := engine.NewEngine(workflowRepo, markingRepo)
	log.Println("Workflow engine initialized")

	h := handler.NewHandler(workflowRepo, markingRepo, eng)
	log.Println("gRPC handler initialized")

	server := grpcserver.NewServer(cfg.Server.GRPCPort, h)

	go func() {
		if err := server.Start(); err != nil {
			log.Fatalf("Failed to start gRPC server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	server.Stop()
	log.Println("Server stopped gracefully")
}
