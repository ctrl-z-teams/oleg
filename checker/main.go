package main

import (
	"log"
	"net"
	"os"

	pb "checker/checker/proto"
	"checker/internal/auth"
	"checker/internal/database"
	"checker/internal/handlers"

	"google.golang.org/grpc"
)

const defaultListenAddr = ":50051"

func main() {
	// Load JWT secrets
	jwtSecret := []byte(os.Getenv("JWT_SECRET"))
	if len(jwtSecret) == 0 {
		log.Fatal("JWT_SECRET must be set")
	}

	betaJwtSecret := []byte(os.Getenv("BETA_JWT_SECRET"))
	if len(betaJwtSecret) == 0 {
		log.Fatal("BETA_JWT_SECRET must be set")
	}

	// Load checker ID
	checkerID := os.Getenv("CHECKER_ID")
	if checkerID == "" {
		log.Fatal("CHECKER_ID must be set")
	}

	// Load database configuration
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "checker")
	dbPassword := os.Getenv("DB_PASSWORD")
	if dbPassword == "" {
		log.Fatal("DB_PASSWORD must be set")
	}
	dbName := getEnv("DB_NAME", "checker")

	// Connect to database
	db, err := database.New(dbHost, dbPort, dbUser, dbPassword, dbName)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer db.Close()

	log.Printf("connected to database at %s:%s", dbHost, dbPort)

	// Get listen address
	addr := getEnv("LISTEN_ADDR", defaultListenAddr)

	// Create TCP listener
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("listen %s: %v", addr, err)
	}

	// Create gRPC server with auth interceptor
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(auth.Interceptor(
			jwtSecret,
			betaJwtSecret,
			pb.Checker_CheckMsg_FullMethodName,
			pb.Checker_BETA_CheckFile_FullMethodName,
		)),
	)

	// Register checker service
	server := handlers.NewServer(jwtSecret, betaJwtSecret, checkerID, db)
	pb.RegisterCheckerServer(grpcServer, server)

	log.Printf("checker server started on %s (checker_id=%s)", addr, checkerID)
	log.Fatal(grpcServer.Serve(lis))
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
