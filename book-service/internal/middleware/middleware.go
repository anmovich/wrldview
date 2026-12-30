// Package middleware need for check auth
package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/anmovich/wrldview/internal/transport"
	grpcpb "github.com/anmovich/wrldview/internal/transport/grpc"
	"github.com/gin-gonic/gin"
)

type Middleware struct {
	rpc grpcpb.AuthRPC
}

func (m Middleware) AuthMiddleware(c *gin.Context) {
	token, err := transport.GetToken(c)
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
	c.Set("userID", credentials.Id)
	c.Next()
}
