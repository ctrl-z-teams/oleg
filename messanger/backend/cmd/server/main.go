package main

import (
	"fmt"
	"log"
	"net"

	"github.com/zevsus/messenger/internal/config"
	"github.com/zevsus/messenger/internal/database"
	"github.com/zevsus/messenger/internal/handlers"
	"github.com/zevsus/messenger/internal/jwt"
	"github.com/zevsus/messenger/internal/middleware"
	"github.com/zevsus/messenger/internal/services"
	"github.com/zevsus/messenger/internal/storage"
	"github.com/zevsus/messenger/internal/store"
	pb "github.com/zevsus/messenger/proto"
	"google.golang.org/grpc"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	db, err := database.NewPostgresDB(database.Config{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		DBName:   cfg.Database.DBName,
		SSLMode:  cfg.Database.SSLMode,
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Println("Connected to database")

	// Initialize stores
	userStore := store.NewUserStore(db)
	conversationStore := store.NewConversationStore(db)
	messageStore := store.NewMessageStore(db)

	// Initialize JWT manager
	jwtManager := jwt.NewManager(
		cfg.JWT.Secret,
		cfg.JWT.ExpirationHours,
		cfg.JWT.CheckerJWTSecret,
	)

	// Initialize file storage
	fileStorage, err := storage.NewFileStorage(cfg.Storage.BasePath)
	if err != nil {
		log.Fatalf("Failed to initialize file storage: %v", err)
	}
	log.Printf("File storage initialized at: %s", cfg.Storage.BasePath)

	// Initialize services
	authService := services.NewAuthService(userStore, jwtManager)
	userService := services.NewUserService(userStore)
	messageService := services.NewMessageService(messageStore, conversationStore, userStore, jwtManager)
	conversationService := services.NewConversationService(conversationStore, messageStore, userStore)

	// Initialize gRPC server with interceptors
	authInterceptor := middleware.NewAuthInterceptor(jwtManager)
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(authInterceptor.Unary()),
		grpc.StreamInterceptor(authInterceptor.Stream()),
	)

	// Register service
	server := handlers.NewServer(authService, userService, messageService, conversationService)
	pb.RegisterMessengerServiceServer(grpcServer, server)

	// Start listening
	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.Server.Port))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	log.Printf("gRPC server listening on port %s", cfg.Server.Port)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}

	_ = fileStorage // Will be used when implementing file upload
}
