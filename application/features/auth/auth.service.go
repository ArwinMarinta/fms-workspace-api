package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"fms-workspace-api/application/features/user"
	"fms-workspace-api/application/helpers"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrUserExists = errors.New(
		"email or username is already registered",
	)

	ErrInvalidCredentials = errors.New(
		"invalid email, username or password",
	)

	ErrRegistrationDisabled = errors.New(
		"registration is currently disabled",
	)

	ErrInvalidRegistration = errors.New(
		"invalid registration data",
	)

	ErrUnauthorized = errors.New(
		"unauthorized",
	)
)

type Service struct {
	userRepository *users.Repository

	jwtManager *helpers.JWTManager

	registerEnabled bool

	dummyPasswordHash string
}

func NewService(
	userRepository *users.Repository,
	jwtManager *helpers.JWTManager,
	registerEnabled bool,
) (*Service, error) {

	dummyHash, err := helpers.HashPassword(
		uuid.NewString(),
	)

	if err != nil {
		return nil, err
	}

	return &Service{
		userRepository:    userRepository,
		jwtManager:        jwtManager,
		registerEnabled:   registerEnabled,
		dummyPasswordHash: dummyHash,
	}, nil
}

// Register creates a new user account.
func (s *Service) Register(
	ctx context.Context,
	request RegisterRequest,
) (*users.User, error) {

	if !s.registerEnabled {
		return nil, ErrRegistrationDisabled
	}

	name := strings.TrimSpace(request.Name)

	email := strings.ToLower(
		strings.TrimSpace(request.Email),
	)

	username := strings.ToLower(
		strings.TrimSpace(request.Username),
	)

	if len([]rune(name)) < 2 ||
		request.Password != request.ConfirmPassword ||
		len([]byte(request.Password)) > 72 {

		return nil, ErrInvalidRegistration
	}

	// Password hashing
	hashedPassword, err := helpers.HashPassword(
		request.Password,
	)

	if err != nil {
		return nil, err
	}

	// Create user
	user := &users.User{
		ID: uuid.New(),

		Name: name,

		Email: email,

		Username: username,

		PasswordHash: hashedPassword,

		Role: "USER",

		IsActive: true,
	}

	err = s.userRepository.Create(
		ctx,
		user,
	)

	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return nil, ErrUserExists
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}

// Login authenticates a registered user.
func (s *Service) Login(
	ctx context.Context,
	request LoginRequest,
) (*LoginResponse, error) {

	identifier := strings.ToLower(
		strings.TrimSpace(request.Identifier),
	)

	user, err := s.userRepository.FindByIdentifier(
		ctx,
		identifier,
	)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		helpers.VerifyPassword(
			request.Password,
			s.dummyPasswordHash,
		)

		return nil, ErrInvalidCredentials
	}

	if err != nil {
		return nil, err
	}

	validPassword := helpers.VerifyPassword(
		request.Password,
		user.PasswordHash,
	)

	if !validPassword || !user.IsActive {
		return nil, ErrInvalidCredentials
	}

	// Generate JWT access token
	accessToken, err := s.jwtManager.GenerateToken(
		user.ID,
	)

	if err != nil {
		return nil, err
	}

	// Update last login
	if err := s.userRepository.UpdateLastLogin(
		ctx,
		user.ID,
	); err != nil {
		return nil, err
	}

	now := time.Now().UTC()

	user.LastLoginAt = &now

	return &LoginResponse{
		AccessToken: accessToken,

		TokenType: "Bearer",

		ExpiresIn: s.jwtManager.ExpiresIn(),

		User: user,
	}, nil
}

// Me returns the authenticated user.
func (s *Service) Me(
	ctx context.Context,
	userID uuid.UUID,
) (*users.User, error) {

	user, err := s.userRepository.FindByID(
		ctx,
		userID,
	)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrUnauthorized
	}

	if err != nil {
		return nil, err
	}

	if !user.IsActive {
		return nil, ErrUnauthorized
	}

	return user, nil
}
