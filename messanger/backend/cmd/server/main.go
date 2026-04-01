package main

import (
	"fmt"
	"log"
	"net"

	"github.com/zevsus/messenger/internal/config"
	grpcHandler "github.com/zevsus/messenger/internal/delivery/grpc"
	"github.com/zevsus/messenger/internal/delivery/grpc/middleware"
	"github.com/zevsus/messenger/internal/infrastructure/database"
	"github.com/zevsus/messenger/internal/infrastructure/jwt"
	"github.com/zevsus/messenger/internal/infrastructure/storage"
	"github.com/zevsus/messenger/internal/repository/postgres"
	"github.com/zevsus/messenger/internal/usecase"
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

	// Initialize repositories
	userRepo := postgres.NewUserRepository(db)
	conversationRepo := postgres.NewConversationRepository(db)
	messageRepo := postgres.NewMessageRepository(db)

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

	// Initialize use cases
	authUseCase := usecase.NewAuthUseCase(userRepo, jwtManager)
	userUseCase := usecase.NewUserUseCase(userRepo)
	messageUseCase := usecase.NewMessageUseCase(messageRepo, conversationRepo, userRepo, jwtManager)
	conversationUseCase := usecase.NewConversationUseCase(conversationRepo, messageRepo, userRepo)

	// Initialize gRPC server with interceptors
	authInterceptor := middleware.NewAuthInterceptor(jwtManager)
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(authInterceptor.Unary()),
		grpc.StreamInterceptor(authInterceptor.Stream()),
	)

	// Register service
	server := grpcHandler.NewServer(authUseCase, userUseCase, messageUseCase, conversationUseCase)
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
