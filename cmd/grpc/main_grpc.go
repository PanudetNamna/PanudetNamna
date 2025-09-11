package main

import (
	user_service "7hunter-test/internal/application/user_service"
	"7hunter-test/internal/config"
	"7hunter-test/internal/domain"
	grpc_user "7hunter-test/internal/infrastructure/grpc"
	mongo_repository "7hunter-test/internal/infrastructure/repository/mongo_repository"
	"7hunter-test/internal/pb/7hunter-test/pb"
	"7hunter-test/internal/util"

	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	mongo "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"google.golang.org/grpc"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	config.LoadConfig("config/config.yaml")
	config.LoadSecret("config/secret.env")

	uri := config.Cfg.MongoDB.URI
	pass := config.Secret.MongoDBPass
	if strings.Contains(uri, "${MONGODB_PASS}") {
		uri = strings.ReplaceAll(uri, "${MONGODB_PASS}", pass)
	}

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatal(err)
	}
	db := client.Database(config.Cfg.MongoDB.Database)

	hasher := util.BcryptHasher{}
	uuidGen := util.GoogleUUIDGenerator{}
	clock := util.SystemClock{}

	userCol := db.Collection("users")
	userRepo := mongo_repository.NewmongoRepo(userCol)
	userService := user_service.NewUserService(userRepo, hasher, uuidGen, clock)
	grpcUserServer := grpc_user.NewUserGRPCServer(userService) // implement pb.UserServiceServer

	port := config.Cfg.GRPC.Port
	if port == 0 {
		port = 50051
	}
	address := fmt.Sprintf(":%d", port)

	lis, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	jwtUtil := util.NewUtilJwt([]byte(config.Secret.JWTSecret))

	interceptor := grpc_user.AuthInterceptor(CheckJWTToken(jwtUtil))
	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(interceptor))
	pb.RegisterUserServiceServer(grpcServer, grpcUserServer)

	go func() {
		log.Printf("gRPC server listening at %s", address)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	// Background goroutine
	StartUserCountBackgroundLogger(ctx, userRepo, 10*time.Second)

	// Graceful shutdown
	shutdownGRPCServer(grpcServer)
}

func StartUserCountBackgroundLogger(ctx context.Context, repo domain.IUserRepository, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				log.Println("Background user counter stopped.")
				return
			case <-ticker.C:
				count, err := repo.Count(ctx)
				if err != nil {
					log.Printf("Count user error: %v", err)
				} else {
					log.Printf("Total users: %d", count)
				}
			}
		}
	}()
}

func shutdownGRPCServer(grpcServer *grpc.Server) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down gRPC server...")
	grpcServer.GracefulStop()
	log.Println("gRPC server exited gracefully")
}

func CheckJWTToken(jwtUtil util.IUtilJwt) func(token string) error {
	return func(token string) error {
		_, err := jwtUtil.ParseJWT(token)
		return err
	}
}
