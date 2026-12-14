package auth

import "fms-workspace-api/application/features/user"

type RegisterRequest struct {
	Name            string `json:"name" binding:"required,min=2,max=150"`
	Username        string `json:"username" binding:"required,min=3,max=50,alphanum"`
	Email           string `json:"email" binding:"required,email,max=255"`
	Password        string `json:"password" binding:"required,min=15,max=72"`
	ConfirmPassword string `json:"confirm_password" binding:"required,eqfield=Password"`
}

type LoginRequest struct {
	Identifier string `json:"identifier" binding:"required,max=255"`
	Password   string `json:"password" binding:"required,max=72"`
}

type LoginResponse struct {
	AccessToken string      `json:"access_token"`
	TokenType   string      `json:"token_type"`
	ExpiresIn   int64       `json:"expires_in"`
	User        *users.User `json:"user"`
}
