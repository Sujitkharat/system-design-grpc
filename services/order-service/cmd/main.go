package main

import (
	"database/sql"
	"log"
	"net"
	"time"

	orderpb "order-service/gen/order"
	userpb "order-service/gen/user"

	"order-service/internal/repository"
	"order-service/internal/server"

	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/redis/go-redis/v9"
)

func main() {

	connStr := "host=postgres user=appuser password=apppass dbname=appdb sslmode=disable"

	var db *sql.DB
	var err error

	for i := 0; i < 10; i++ {
		db, err = sql.Open("postgres", connStr)
		if err == nil {
			if err = db.Ping(); err == nil {
				break
			}
		}
		log.Println("Waiting for database...")
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("DB connection failed:", err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr: "redis:6379",
	})

	// Create orders table
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS orders (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL,
			product_name TEXT NOT NULL,
			quantity INT NOT NULL,
			price DOUBLE PRECISION NOT NULL,
			status TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT NOW()
		);
	`)
	if err != nil {
		log.Fatal(err)
	}

	// Create idempotency key table
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS idempotency_keys (
			key TEXT PRIMARY KEY,
			order_id UUID NOT NULL,
			created_at TIMESTAMP DEFAULT NOW()
		);
	`)
	if err != nil {
		log.Fatal(err)
	}

	// gRPC client to User Service
	userConn, err := grpc.Dial(
		"user-service:50051",
		grpc.WithInsecure(),
	)
	if err != nil {
		log.Fatal(err)
	}

	userClient := userpb.NewUserServiceClient(userConn)

	repo := &repository.OrderRepository{DB: db}

	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	orderpb.RegisterOrderServiceServer(
		grpcServer,
		&server.OrderServer{
			Repo:       repo,
			UserClient: userClient,
			Redis:      rdb,
		},
	)

	reflection.Register(grpcServer)

	log.Println("Order Service running on :50052")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
