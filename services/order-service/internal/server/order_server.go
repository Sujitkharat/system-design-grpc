package server

import (
	"context"
	"fmt"
	"log"

	orderpb "order-service/gen/order"
	userpb "order-service/gen/user"

	"order-service/internal/repository"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type OrderServer struct {
	orderpb.UnimplementedOrderServiceServer
	Repo       *repository.OrderRepository
	UserClient userpb.UserServiceClient
	Redis      *redis.Client
}

func (s *OrderServer) CreateOrder(
	ctx context.Context,
	req *orderpb.CreateOrderRequest,
) (*orderpb.CreateOrderResponse, error) {

	// 1️⃣ Validate user via gRPC
	userResp, err := s.UserClient.ValidateUser(
		ctx,
		&userpb.ValidateUserRequest{
			UserId: req.UserId,
		},
	)

	if err != nil {
		return nil, status.Errorf(
			codes.Unavailable,
			"user service unavailable: %v",
			err,
		)
	}

	if !userResp.Exists {
		return nil, status.Error(
			codes.NotFound,
			"user not found",
		)
	}

	// 2️⃣ Insert order into DB
	order, err := s.Repo.Create(
		req.UserId,
		req.ProductName,
		req.Quantity,
		req.Price,
	)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create order: %v", err)
	}

	event := fmt.Sprintf(
		`{"order_id":"%s","user_id":"%s"}`,
		order.ID,
		order.UserID,
	)

	err = s.Redis.LPush(ctx, "order_events", event).Err()
	if err != nil {
		log.Println("Failed to publish event:", err)
	}

	return &orderpb.CreateOrderResponse{
		OrderId: order.ID,
		Status:  order.Status,
	}, nil
}

func (s *OrderServer) GetOrder(
	ctx context.Context,
	req *orderpb.GetOrderRequest,
) (*orderpb.GetOrderResponse, error) {

	order, err := s.Repo.Get(req.OrderId)
	if err != nil {
		return nil, status.Error(codes.NotFound, "order not found")
	}

	return &orderpb.GetOrderResponse{
		OrderId:     order.ID,
		UserId:      order.UserID,
		ProductName: order.Product,
		Quantity:    order.Quantity,
		Price:       order.Price,
		Status:      order.Status,
		CreatedAt:   order.CreatedAt.Unix(),
	}, nil
}
