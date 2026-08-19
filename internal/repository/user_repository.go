package repository

import (
	"context"
)

// User đại diện cho thực thể người dùng
type User struct {
	ID    string
	Email string
}

// UserRepository định nghĩa giao diện thao tác với dữ liệu người dùng
type UserRepository interface {
	// FindByID tìm kiếm người dùng theo ID
	FindByID(ctx context.Context, id string) (*User, error)
	// Create tạo mới một người dùng
	Create(ctx context.Context, user *User) error
}
