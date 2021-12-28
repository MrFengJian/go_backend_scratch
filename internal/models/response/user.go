package response

import (
	"backend_scratch/internal/db/dto"
)

type LoginResponse struct {
	UserId   int64    `json:"user_id"`
	Username string   `json:"username"`
	Token    string   `json:"token"`
	Roles    []string `json:"roles,omitempty"`
}

type UserResponse struct {
	Id       int64    `json:"id"`
	Username string   `json:"username"`
	Roles    []string `json:"roles,omitempty"`
}

func NewLoginResponse(user *dto.User, tokenStr string) LoginResponse {
	return LoginResponse{
		UserId:   user.Id,
		Username: user.Username,
		Token:    tokenStr,
		Roles:    []string{"admin"},
	}
}

func NewUserResponse(user *dto.User) UserResponse {
	return UserResponse{
		Id:       user.Id,
		Username: user.Username,
		Roles:    []string{user.Role},
	}
}
