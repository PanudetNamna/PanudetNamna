package main

import (
	user_service "7hunter-test/internal/application/user_service"
	"7hunter-test/internal/config"
	"7hunter-test/internal/domain"
	router "7hunter-test/internal/infrastructure/http"
	user_handler "7hunter-test/internal/infrastructure/http/user_handler"
	mongo_repository "7hunter-test/internal/infrastructure/repository/mongo_repository"
	"7hunter-test/internal/util"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	mongo "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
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

	utiJwt := util.NewUtilJwt([]byte(config.Secret.JWTSecret))
	middleware := router.NewMiddleware(utiJwt)

	userCol := db.Collection("users")
	userRepo := mongo_repository.NewmongoRepo(userCol)
	userService := user_service.NewUserService(userRepo, hasher, uuidGen, clock)
	handler := user_handler.NewUserHandler(userService, utiJwt)

	e := router.NewRouter(handler, middleware)

	go func() {
		port := config.Cfg.App.Port
		if port == 0 {
			port = 8080
		}
		if err := e.Start(":" + fmt.Sprintf("%d", port)); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// Background goroutine
	StartUserCountBackgroundLogger(ctx, userRepo, 10*time.Second)

	// เรียกใช้งาน graceful shutdown
	shutdownServer(e, 10*time.Second)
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

func shutdownServer(e *echo.Echo, timeout time.Duration) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server exited gracefully")
}
