package server

import (
	"context"
	"user-service/internal/repository"

	userpb "user-service/gen/user"
)

type UserServer struct {
	userpb.UnimplementedUserServiceServer
	Repo *repository.UserRepository
}

func (s *UserServer) CreateUser(
	ctx context.Context,
	req *userpb.CreateUserRequest,
) (*userpb.CreateUserResponse, error) {

	id, err := s.Repo.Create(req.Name, req.Email)
	if err != nil {
		return nil, err
	}

	return &userpb.CreateUserResponse{
		UserId: id,
	}, nil
}

func (s *UserServer) GetUser(
	ctx context.Context,
	req *userpb.GetUserRequest,
) (*userpb.GetUserResponse, error) {

	user, err := s.Repo.Get(req.UserId)
	if err != nil {
		return nil, err
	}

	return &userpb.GetUserResponse{
		UserId:    user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Unix(),
	}, nil
}

func (s *UserServer) ValidateUser(
	ctx context.Context,
	req *userpb.ValidateUserRequest,
) (*userpb.ValidateUserResponse, error) {

	exists, err := s.Repo.Exists(req.UserId)
	if err != nil {
		return nil, err
	}

	return &userpb.ValidateUserResponse{
		Exists: exists,
	}, nil
}
