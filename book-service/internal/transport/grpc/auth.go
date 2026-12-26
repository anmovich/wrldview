package grpcpb

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type AuthRPC struct {
	Client AuthClient
}

func NewGRPC(link string) (AuthRPC, error) {
	conn, err := grpc.NewClient(link, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return AuthRPC{}, err
	}

	client := NewAuthClient(conn)
	return AuthRPC{
		Client: client,
	}, nil
}
