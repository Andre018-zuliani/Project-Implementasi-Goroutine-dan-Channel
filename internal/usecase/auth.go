package usecase

import (
	"context"
	"fmt"
	"session-23/internal/data/repository"
	"session-23/internal/dto"
	"time"
)

type ServiceAuth struct {
	Repo repository.Repository
}

func NewServiceAuth(repo *repository.Repository) *ServiceAuth {
	return &ServiceAuth{Repo: *repo}
}

func (s *ServiceAuth) Login(ctx context.Context, req dto.LoginRequest) (dto.LoginResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	// Validate input
	if req.Username == "" || req.Password == "" {
		return dto.LoginResponse{
			Success: false,
			Message: "Username and password are required",
		}, nil
	}

	// Get user from database
	user, err := s.Repo.RepositoryUser.GetUserByUsername(ctx, req.Username)
	if err != nil {
		return dto.LoginResponse{
			Success: false,
			Message: "Invalid username or password",
		}, nil
	}

	// Verify password (in production, use bcrypt or similar)
	if user.Password != req.Password {
		return dto.LoginResponse{
			Success: false,
			Message: "Invalid username or password",
		}, nil
	}

	// Return success response
	return dto.LoginResponse{
		Success: true,
		Message: "Login successful",
		User: &dto.UserResponse{
			ID:       user.ID,
			Username: user.Username,
			Email:    user.Email,
		},
	}, nil
}
