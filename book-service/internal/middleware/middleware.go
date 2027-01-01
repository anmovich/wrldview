// Package middleware need for check auth
package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	grpcpb "github.com/anmovich/wrldview/internal/transport/grpc"
	"github.com/gin-gonic/gin"
)

type Middleware struct {
	rpc grpcpb.AuthRPC
}

func New(rpc grpcpb.AuthRPC) Middleware {
	return Middleware{
		rpc: rpc,
	}
}

func (m Middleware) AuthMiddleware(c *gin.Context) {
	token, err := GetToken(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{})
		return
	}
	ctx, cancel := context.WithTimeout(c, 500*time.Millisecond)
	defer cancel()
	credentials, err := m.rpc.Client.Validate(ctx, &grpcpb.AuthValidateRequest{Token: token})
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{})
		return
	}
	c.Set("userID", int(credentials.Id))
	c.Next()
}

func GetToken(c *gin.Context) (string, error) {
	token, err := c.Cookie("Authorization")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{})
		slog.Info(err.Error())
		return "", err
	}
	return token, err
}
