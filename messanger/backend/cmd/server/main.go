package main

import (
	"fmt"
	"net"

	"github.com/zevsus/messenger/internal/config"
	"github.com/zevsus/messenger/internal/database"
	"github.com/zevsus/messenger/internal/handlers"
	"github.com/zevsus/messenger/internal/jwt"
	"github.com/zevsus/messenger/internal/logger"
	"github.com/zevsus/messenger/internal/middleware"
	"github.com/zevsus/messenger/internal/services"
	"github.com/zevsus/messenger/internal/storage"
	"github.com/zevsus/messenger/internal/store"
	pb "github.com/zevsus/messenger/proto"
	"google.golang.org/grpc"
)

func main() {
	// Setup logger from environment
	logger.SetupFromEnv()
	logger.Info("Starting Messenger Backend Service")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("Failed to load config: %v", err)
	}
	logger.Debug("Configuration loaded successfully")

	// Initialize database
	logger.Info("Connecting to database at %s:%s", cfg.Database.Host, cfg.Database.Port)
	db, err := database.NewPostgresDB(database.Config{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		DBName:   cfg.Database.DBName,
		SSLMode:  cfg.Database.SSLMode,
	})
	if err != nil {
		logger.Fatal("Failed to connect to database: %v", err)
	}
	defer db.Close()
	logger.Info("Connected to database successfully")

	// Initialize stores
	logger.Debug("Initializing data stores")
	userStore := store.NewUserStore(db)
	conversationStore := store.NewConversationStore(db)
	messageStore := store.NewMessageStore(db)

	// Initialize JWT manager
	logger.Debug("Initializing JWT manager")
	jwtManager := jwt.NewManager(
		cfg.JWT.Secret,
		cfg.JWT.ExpirationHours,
		cfg.JWT.CheckerJWTSecret,
	)

	// Initialize file storage
	logger.Info("Initializing file storage at: %s", cfg.Storage.BasePath)
	fileStorage, err := storage.NewFileStorage(cfg.Storage.BasePath)
	if err != nil {
		logger.Fatal("Failed to initialize file storage: %v", err)
	}
	logger.Info("File storage initialized successfully")

	// Initialize services
	logger.Debug("Initializing business services")
	authService := services.NewAuthService(userStore, jwtManager)
	userService := services.NewUserService(userStore)
	messageService := services.NewMessageService(messageStore, conversationStore, userStore, jwtManager)
	conversationService := services.NewConversationService(conversationStore, messageStore, userStore)

	// Initialize gRPC server with interceptors
	logger.Debug("Setting up gRPC server with interceptors")
	authInterceptor := middleware.NewAuthInterceptor(jwtManager)
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(authInterceptor.Unary()),
		grpc.StreamInterceptor(authInterceptor.Stream()),
	)

	// Register service
	server := handlers.NewServer(authService, userService, messageService, conversationService)
	pb.RegisterMessengerServiceServer(grpcServer, server)
	logger.Info("gRPC services registered")

	// Start listening
	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.Server.Port))
	if err != nil {
		logger.Fatal("Failed to listen on port %s: %v", cfg.Server.Port, err)
	}

	logger.Info("gRPC server listening on port %s", cfg.Server.Port)
	if err := grpcServer.Serve(listener); err != nil {
		logger.Fatal("Failed to serve: %v", err)
	}

	_ = fileStorage // Will be used when implementing file upload
}
