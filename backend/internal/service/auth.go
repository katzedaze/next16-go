package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/katzedaze/next16-go/internal/domain"
	"github.com/katzedaze/next16-go/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailAlreadyExists = errors.New("email already exists")
)

type AuthService struct {
	userRepo  *repository.UserRepository
	tokenRepo *repository.TokenRepository
	jwtSvc    *JWTService
}

func NewAuthService(userRepo *repository.UserRepository, tokenRepo *repository.TokenRepository, jwtSvc *JWTService) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
		jwtSvc:    jwtSvc,
	}
}

// HashPassword creates a bcrypt hash of the password
func (s *AuthService) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}
	return string(hash), nil
}

// VerifyPassword compares a password with its hash
func (s *AuthService) VerifyPassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

// Signup creates a new user account
func (s *AuthService) Signup(ctx context.Context, email, password string, name *string) (*domain.User, string, string, error) {
	// Hash the password
	passwordHash, err := s.HashPassword(password)
	if err != nil {
		return nil, "", "", err
	}

	// Create the user
	user, err := s.userRepo.Create(ctx, email, passwordHash, name)
	if err != nil {
		if errors.Is(err, repository.ErrUserAlreadyExists) {
			return nil, "", "", ErrEmailAlreadyExists
		}
		return nil, "", "", fmt.Errorf("failed to create user: %w", err)
	}

	// Generate tokens
	accessToken, err := s.jwtSvc.GenerateAccessToken(user.ID, user.Email)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := s.jwtSvc.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store refresh token in database
	tokenHash := s.jwtSvc.HashToken(refreshToken)
	expiresAt := time.Now().Add(s.jwtSvc.GetRefreshExpiry())
	_, err = s.tokenRepo.CreateRefreshToken(ctx, user.ID, tokenHash, expiresAt)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to store refresh token: %w", err)
	}

	return user, accessToken, refreshToken, nil
}

// Login authenticates a user and returns tokens
func (s *AuthService) Login(ctx context.Context, email, password string) (*domain.User, string, string, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, "", "", ErrInvalidCredentials
		}
		return nil, "", "", fmt.Errorf("failed to find user: %w", err)
	}

	// Verify password
	if err := s.VerifyPassword(user.PasswordHash, password); err != nil {
		return nil, "", "", ErrInvalidCredentials
	}

	// Generate tokens
	accessToken, err := s.jwtSvc.GenerateAccessToken(user.ID, user.Email)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := s.jwtSvc.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store refresh token in database
	tokenHash := s.jwtSvc.HashToken(refreshToken)
	expiresAt := time.Now().Add(s.jwtSvc.GetRefreshExpiry())
	_, err = s.tokenRepo.CreateRefreshToken(ctx, user.ID, tokenHash, expiresAt)
	if err != nil {
		return nil, "", "", fmt.Errorf("failed to store refresh token: %w", err)
	}

	return user, accessToken, refreshToken, nil
}

// RefreshTokens generates new tokens using a refresh token
func (s *AuthService) RefreshTokens(ctx context.Context, refreshToken string) (string, string, error) {
	// Validate refresh token
	userID, err := s.jwtSvc.ValidateRefreshToken(refreshToken)
	if err != nil {
		return "", "", err
	}

	// Check if token exists in database and is valid
	tokenHash := s.jwtSvc.HashToken(refreshToken)
	storedToken, err := s.tokenRepo.FindByTokenHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, repository.ErrTokenNotFound) {
			return "", "", ErrInvalidToken
		}
		return "", "", fmt.Errorf("failed to find refresh token: %w", err)
	}

	// Check if token is valid (not revoked and not expired)
	if !storedToken.IsValid() {
		return "", "", ErrInvalidToken
	}

	// Get user information for access token
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return "", "", ErrInvalidToken
		}
		return "", "", fmt.Errorf("failed to find user: %w", err)
	}

	// Revoke old refresh token
	if err := s.tokenRepo.RevokeToken(ctx, tokenHash); err != nil {
		return "", "", fmt.Errorf("failed to revoke old token: %w", err)
	}

	// Generate new tokens
	newAccessToken, err := s.jwtSvc.GenerateAccessToken(user.ID, user.Email)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate access token: %w", err)
	}

	newRefreshToken, err := s.jwtSvc.GenerateRefreshToken(user.ID)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store new refresh token
	newTokenHash := s.jwtSvc.HashToken(newRefreshToken)
	expiresAt := time.Now().Add(s.jwtSvc.GetRefreshExpiry())
	_, err = s.tokenRepo.CreateRefreshToken(ctx, user.ID, newTokenHash, expiresAt)
	if err != nil {
		return "", "", fmt.Errorf("failed to store refresh token: %w", err)
	}

	return newAccessToken, newRefreshToken, nil
}

// Logout revokes a refresh token
func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	tokenHash := s.jwtSvc.HashToken(refreshToken)
	if err := s.tokenRepo.RevokeToken(ctx, tokenHash); err != nil {
		if errors.Is(err, repository.ErrTokenNotFound) {
			// Token doesn't exist, consider logout successful
			return nil
		}
		return fmt.Errorf("failed to revoke token: %w", err)
	}
	return nil
}

// LogoutAllSessions revokes all refresh tokens for a user
func (s *AuthService) LogoutAllSessions(ctx context.Context, userID string) error {
	if err := s.tokenRepo.RevokeAllUserTokens(ctx, userID); err != nil {
		return fmt.Errorf("failed to revoke all user tokens: %w", err)
	}
	return nil
}

// GetRefreshExpiry returns the refresh token expiry duration
func (s *AuthService) GetRefreshExpiry() time.Duration {
	return s.jwtSvc.GetRefreshExpiry()
}
