package app

import (
	"log/slog"
	"time"

	grpcapp "github.com/artlink52/grpc-auth-service/sso/internal/app/grpc"
	"github.com/artlink52/grpc-auth-service/sso/internal/services/auth"
	"github.com/artlink52/grpc-auth-service/sso/internal/storage/sqlite"
)

type App struct {
	GRPCSrv *grpcapp.App
}

func New(
	log *slog.Logger,
	grpcPort int,
	grpcTimeout time.Duration,
	storagePath string,
	tokenTTL time.Duration,
) *App {

	storage, err := sqlite.New(storagePath)
	if err != nil {
		panic(err)
	}

	authService := auth.New(log, storage, storage, storage, tokenTTL)

	grpcApp := grpcapp.New(log, authService, grpcPort, grpcTimeout)

	return &App{
		GRPCSrv: grpcApp,
	}
}
