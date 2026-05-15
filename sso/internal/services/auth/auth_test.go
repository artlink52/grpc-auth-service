package auth_test

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/artlink52/grpc-auth-service/sso/internal/domain/models"
	"github.com/artlink52/grpc-auth-service/sso/internal/services/auth"
	"github.com/artlink52/grpc-auth-service/sso/internal/storage"
	"golang.org/x/crypto/bcrypt"
)

type mockStorage struct {
	saveUser func(ctx context.Context, email string, passHash []byte) (int64, error)
	user     func(ctx context.Context, email string) (models.User, error)
	isAdmin  func(ctx context.Context, userID int64) (bool, error)
	app      func(ctx context.Context, appID int) (models.App, error)
}

func (m *mockStorage) SaveUser(ctx context.Context, email string, passHash []byte) (int64, error) {
	return m.saveUser(ctx, email, passHash)
}
func (m *mockStorage) User(ctx context.Context, email string) (models.User, error) {
	return m.user(ctx, email)
}
func (m *mockStorage) IsAdmin(ctx context.Context, userID int64) (bool, error) {
	return m.isAdmin(ctx, userID)
}
func (m *mockStorage) App(ctx context.Context, appID int) (models.App, error) {
	return m.app(ctx, appID)
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError + 1}))
}

func hashPass(t *testing.T, password string) []byte {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func newService(mock *mockStorage) *auth.Auth {
	return auth.New(discardLogger(), mock, mock, mock, time.Hour)
}

func TestLogin_Success(t *testing.T) {
	passHash := hashPass(t, "secret123")
	mock := &mockStorage{
		user: func(_ context.Context, email string) (models.User, error) {
			return models.User{ID: 1, Email: email, PassHash: passHash}, nil
		},
		app: func(_ context.Context, appID int) (models.App, error) {
			return models.App{ID: appID, Name: "test", Secret: "app-secret"}, nil
		},
	}

	token, err := newService(mock).Login(context.Background(), "user@example.com", "secret123", 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}
}

func TestLogin_UserNotFound(t *testing.T) {
	mock := &mockStorage{
		user: func(_ context.Context, _ string) (models.User, error) {
			return models.User{}, storage.ErrUserNotFound
		},
	}

	_, err := newService(mock).Login(context.Background(), "unknown@example.com", "password", 1)
	if !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	passHash := hashPass(t, "correctpassword")
	mock := &mockStorage{
		user: func(_ context.Context, email string) (models.User, error) {
			return models.User{ID: 1, Email: email, PassHash: passHash}, nil
		},
	}

	_, err := newService(mock).Login(context.Background(), "user@example.com", "wrongpassword", 1)
	if !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestRegisterNewUser_Success(t *testing.T) {
	mock := &mockStorage{
		saveUser: func(_ context.Context, _ string, _ []byte) (int64, error) {
			return 42, nil
		},
	}

	uid, err := newService(mock).RegisterNewUser(context.Background(), "new@example.com", "password123")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if uid != 42 {
		t.Fatalf("expected uid 42, got %d", uid)
	}
}

func TestRegisterNewUser_UserExists(t *testing.T) {
	mock := &mockStorage{
		saveUser: func(_ context.Context, _ string, _ []byte) (int64, error) {
			return 0, storage.ErrUserExists
		},
	}

	_, err := newService(mock).RegisterNewUser(context.Background(), "existing@example.com", "password123")
	if !errors.Is(err, auth.ErrUserExists) {
		t.Fatalf("expected ErrUserExists, got %v", err)
	}
}

func TestIsAdmin_True(t *testing.T) {
	mock := &mockStorage{
		isAdmin: func(_ context.Context, _ int64) (bool, error) {
			return true, nil
		},
	}

	isAdmin, err := newService(mock).IsAdmin(context.Background(), 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !isAdmin {
		t.Fatal("expected isAdmin=true")
	}
}

func TestIsAdmin_False(t *testing.T) {
	mock := &mockStorage{
		isAdmin: func(_ context.Context, _ int64) (bool, error) {
			return false, nil
		},
	}

	isAdmin, err := newService(mock).IsAdmin(context.Background(), 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if isAdmin {
		t.Fatal("expected isAdmin=false")
	}
}

func TestIsAdmin_UserNotFound(t *testing.T) {
	mock := &mockStorage{
		isAdmin: func(_ context.Context, _ int64) (bool, error) {
			return false, storage.ErrAppNotFound
		},
	}

	_, err := newService(mock).IsAdmin(context.Background(), 999)
	if !errors.Is(err, auth.ErrInvalidAppID) {
		t.Fatalf("expected ErrInvalidAppID, got %v", err)
	}
}