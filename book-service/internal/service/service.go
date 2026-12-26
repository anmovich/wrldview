package service

import (
	"github.com/anmovich/wrldview/internal/repository"
	grpcpb "github.com/anmovich/wrldview/internal/transport/grpc"
	"github.com/anmovich/wrldview/pkg/storage"
)

type Service struct {
	Repo    repository.Repository
	storage storage.Storage
	rpc     grpcpb.AuthRPC
}

func New(repo repository.Repository, storage storage.Storage, rpc grpcpb.AuthRPC) *Service {
	return &Service{
		Repo:    repo,
		storage: storage,
		rpc:     rpc,
	}
}

func NewTest(repo repository.Repository) *Service {
	return &Service{
		Repo: repo,
	}
}
