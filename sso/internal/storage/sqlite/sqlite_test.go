package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/artlink52/grpc-auth-service/sso/internal/storage"
	_ "github.com/mattn/go-sqlite3"
)

func setupTestStorage(t *testing.T) *Storage {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
		CREATE TABLE users (
			id       INTEGER PRIMARY KEY,
			email    TEXT NOT NULL UNIQUE,
			pass_hash BLOB NOT NULL,
			is_admin BOOLEAN NOT NULL DEFAULT FALSE
		);
		CREATE TABLE apps (
			id     INTEGER PRIMARY KEY,
			name   TEXT NOT NULL UNIQUE,
			secret TEXT NOT NULL UNIQUE
		);
	`)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return &Storage{db: db}
}

func TestSaveUser_Success(t *testing.T) {
	s := setupTestStorage(t)
	id, err := s.SaveUser(context.Background(), "user@example.com", []byte("hash"))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if id == 0 {
		t.Fatal("expected non-zero user id")
	}
}

func TestSaveUser_Duplicate(t *testing.T) {
	s := setupTestStorage(t)
	_, _ = s.SaveUser(context.Background(), "user@example.com", []byte("hash"))
	_, err := s.SaveUser(context.Background(), "user@example.com", []byte("hash"))
	if !errors.Is(err, storage.ErrUserExists) {
		t.Fatalf("expected ErrUserExists, got %v", err)
	}
}

func TestUser_Found(t *testing.T) {
	s := setupTestStorage(t)
	_, _ = s.SaveUser(context.Background(), "user@example.com", []byte("myhash"))

	u, err := s.User(context.Background(), "user@example.com")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if u.Email != "user@example.com" {
		t.Errorf("expected email user@example.com, got %s", u.Email)
	}
}

func TestUser_NotFound(t *testing.T) {
	s := setupTestStorage(t)
	_, err := s.User(context.Background(), "missing@example.com")
	if !errors.Is(err, storage.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestIsAdmin_DefaultFalse(t *testing.T) {
	s := setupTestStorage(t)
	id, _ := s.SaveUser(context.Background(), "user@example.com", []byte("hash"))

	isAdmin, err := s.IsAdmin(context.Background(), id)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if isAdmin {
		t.Fatal("expected is_admin=false by default")
	}
}

func TestIsAdmin_UserNotFound(t *testing.T) {
	s := setupTestStorage(t)
	_, err := s.IsAdmin(context.Background(), 9999)
	if !errors.Is(err, storage.ErrAppNotFound) {
		t.Fatalf("expected ErrAppNotFound, got %v", err)
	}
}

func TestApp_Found(t *testing.T) {
	s := setupTestStorage(t)
	_, err := s.db.Exec("INSERT INTO apps (id, name, secret) VALUES (1, 'myapp', 'mysecret')")
	if err != nil {
		t.Fatal(err)
	}

	app, err := s.App(context.Background(), 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if app.Name != "myapp" {
		t.Errorf("expected app name 'myapp', got %s", app.Name)
	}
	if app.Secret != "mysecret" {
		t.Errorf("expected secret 'mysecret', got %s", app.Secret)
	}
}

func TestApp_NotFound(t *testing.T) {
	s := setupTestStorage(t)
	_, err := s.App(context.Background(), 999)
	if !errors.Is(err, storage.ErrAppNotFound) {
		t.Fatalf("expected ErrAppNotFound, got %v", err)
	}
}