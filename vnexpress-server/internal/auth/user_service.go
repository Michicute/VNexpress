package auth

import (
	"context"
	"errors"

	"github.com/Michicute/VNexpress/internal/database/sqlc"
	"github.com/jackc/pgx/v5"
)

type UserService struct {
	queries *sqlc.Queries
	auth    *Service
}

type UserView struct {
	ID    int64
	Email string
	Role  string
}

func NewUserService(queries *sqlc.Queries, authService *Service) *UserService {
	return &UserService{
		queries: queries,
		auth:    authService,
	}
}

type LoginResult struct {
	UserID      int64
	Email       string
	Role        string
	AccessToken string
}

func (s *UserService) Login(ctx context.Context, email string, password string) (LoginResult, error) {
	user, err := s.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return LoginResult{}, ErrInvalidCredentials
		}
		return LoginResult{}, err
	}

	if err := s.auth.CheckPassword(password, user.PasswordHash); err != nil {
		return LoginResult{}, err
	}

	token, err := s.auth.CreateAccessToken(user.ID, user.Email, user.Role)
	if err != nil {
		return LoginResult{}, err
	}

	return LoginResult{
		UserID:      user.ID,
		Email:       user.Email,
		Role:        user.Role,
		AccessToken: token,
	}, nil
}

func (s *UserService) ListUsers(ctx context.Context) ([]UserView, error) {
	rows, err := s.queries.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	users := make([]UserView, 0, len(rows))
	for _, row := range rows {
		users = append(users, UserView{
			ID:    row.ID,
			Email: row.Email,
			Role:  row.Role,
		})
	}

	return users, nil
}

func (s *UserService) CreateUser(ctx context.Context, email string, password string, role string) (UserView, error) {
	passwordHash, err := s.auth.HashPassword(password)
	if err != nil {
		return UserView{}, err
	}

	user, err := s.queries.CreateUser(ctx, sqlc.CreateUserParams{
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
	})
	if err != nil {
		return UserView{}, err
	}

	return UserView{
		ID:    user.ID,
		Email: user.Email,
		Role:  user.Role,
	}, nil
}
