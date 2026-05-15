package auth

import (
	"testing"

	"github.com/artlink52/grpc-auth-service/protos/gen/go/sso"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func checkCode(t *testing.T, err error, want codes.Code) {
	t.Helper()
	if want == codes.OK {
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
		return
	}
	st, ok := status.FromError(err)
	if !ok {
		t.Fatalf("expected gRPC status error, got %v", err)
	}
	if st.Code() != want {
		t.Errorf("expected code %v, got %v", want, st.Code())
	}
}

func TestValidateLogin(t *testing.T) {
	tests := []struct {
		name     string
		req      *sso.LoginRequest
		wantCode codes.Code
	}{
		{"valid", &sso.LoginRequest{Email: "user@example.com", Password: "pass123", AppId: 1}, codes.OK},
		{"empty email", &sso.LoginRequest{Email: "", Password: "pass123", AppId: 1}, codes.InvalidArgument},
		{"invalid email", &sso.LoginRequest{Email: "not-an-email", Password: "pass123", AppId: 1}, codes.InvalidArgument},
		{"empty password", &sso.LoginRequest{Email: "user@example.com", Password: "", AppId: 1}, codes.InvalidArgument},
		{"short password", &sso.LoginRequest{Email: "user@example.com", Password: "abc", AppId: 1}, codes.InvalidArgument},
		{"missing app_id", &sso.LoginRequest{Email: "user@example.com", Password: "pass123", AppId: 0}, codes.InvalidArgument},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkCode(t, validateLogin(tt.req), tt.wantCode)
		})
	}
}

func TestValidateRegister(t *testing.T) {
	tests := []struct {
		name     string
		req      *sso.RegisterRequest
		wantCode codes.Code
	}{
		{"valid", &sso.RegisterRequest{Email: "user@example.com", Password: "pass123"}, codes.OK},
		{"empty email", &sso.RegisterRequest{Email: "", Password: "pass123"}, codes.InvalidArgument},
		{"invalid email", &sso.RegisterRequest{Email: "bad-email", Password: "pass123"}, codes.InvalidArgument},
		{"empty password", &sso.RegisterRequest{Email: "user@example.com", Password: ""}, codes.InvalidArgument},
		{"short password", &sso.RegisterRequest{Email: "user@example.com", Password: "abc"}, codes.InvalidArgument},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkCode(t, validateRegister(tt.req), tt.wantCode)
		})
	}
}

func TestValidateIsAdmin(t *testing.T) {
	if err := validateIsAdmin(&sso.IsAdminRequest{UserId: 0}); err == nil {
		t.Error("expected error for user_id=0, got nil")
	}
	if err := validateIsAdmin(&sso.IsAdminRequest{UserId: 1}); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}