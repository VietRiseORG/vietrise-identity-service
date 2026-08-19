package service

import (
	"context"

	"github.com/VietRiseORG/vietrise-identity-service/internal/repository"
)

// UserService định nghĩa logic nghiệp vụ cho người dùng
type UserService interface {
	// GetUser lấy thông tin người dùng theo ID
	GetUser(ctx context.Context, id string) (*repository.User, error)
}

type userServiceImpl struct {
	repo repository.UserRepository
}

// NewUserService tạo mới UserService
func NewUserService(repo repository.UserRepository) UserService {
	return &userServiceImpl{
		repo: repo,
	}
}

// GetUser lấy thông tin người dùng theo ID
func (s *userServiceImpl) GetUser(ctx context.Context, id string) (*repository.User, error) {
	// Logic nghiệp vụ trước khi gọi database
	return s.repo.FindByID(ctx, id)
}
