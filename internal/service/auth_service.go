package service

import (
	"context"
	"errors"
	"time"
	"backend/internal/model"
	"backend/internal/repository"
	jwtpkg "backend/pkg/jwt"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailExists      = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type AuthTokens struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	User         model.User `json:"user"`
}

type AuthService interface {
	Register(ctx context.Context, email, password, name string) (*AuthTokens, error)
	Login(ctx context.Context, email, password string) (*AuthTokens, error)
	RefreshToken(ctx context.Context, refreshToken string) (*AuthTokens, error)
	GetMe(ctx context.Context, userID string) (*model.User, error)
	UpdateMe(ctx context.Context, userID string, updates map[string]interface{}) (*model.User, error)
}

type authService struct {
	userRepo repository.UserRepository
	jwt      *jwtpkg.Manager
}

func NewAuthService(r repository.UserRepository, j *jwtpkg.Manager) AuthService {
	return &authService{userRepo: r, jwt: j}
}

func (s *authService) Register(ctx context.Context, email, password, name string) (*AuthTokens, error) {
	if _, err := s.userRepo.FindByEmail(ctx, email); err == nil {
		return nil, ErrEmailExists
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil { return nil, err }
	user := &model.User{Email: email, PasswordHash: string(hash), Name: name, PreferredCurrency: "TWD"}
	if err := s.userRepo.Create(ctx, user); err != nil { return nil, err }
	return s.issueTokens(user)
}

func (s *authService) Login(ctx context.Context, email, password string) (*AuthTokens, error) {
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil { return nil, ErrInvalidCredentials }
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}
	return s.issueTokens(user)
}

func (s *authService) RefreshToken(ctx context.Context, tok string) (*AuthTokens, error) {
	claims, err := s.jwt.Parse(tok)
	if err != nil || claims.Type != "refresh" { return nil, errors.New("invalid refresh token") }
	user, err := s.userRepo.FindByID(ctx, claims.UserID)
	if err != nil { return nil, err }
	return s.issueTokens(user)
}

func (s *authService) GetMe(ctx context.Context, userID string) (*model.User, error) {
	id, err := uuid.Parse(userID)
	if err != nil { return nil, err }
	return s.userRepo.FindByID(ctx, id)
}

func (s *authService) UpdateMe(ctx context.Context, userID string, updates map[string]interface{}) (*model.User, error) {
	id, _ := uuid.Parse(userID)
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil { return nil, err }
	if v, ok := updates["name"].(string); ok { user.Name = v }
	if v, ok := updates["avatar_url"].(string); ok { user.AvatarURL = v }
	if v, ok := updates["preferred_currency"].(string); ok { user.PreferredCurrency = v }
	user.UpdatedAt = time.Now()
	return user, s.userRepo.Update(ctx, user)
}

func (s *authService) issueTokens(user *model.User) (*AuthTokens, error) {
	at, err := s.jwt.Access(user.ID, user.Email)
	if err != nil { return nil, err }
	rt, err := s.jwt.Refresh(user.ID, user.Email)
	if err != nil { return nil, err }
	return &AuthTokens{AccessToken: at, RefreshToken: rt, User: *user}, nil
}
