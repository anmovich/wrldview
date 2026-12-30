// Package transport is RestAPI
package transport

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/anmovich/wrldview/pkg/shutdown"
	"github.com/gin-gonic/gin"
)

type Server struct {
	Port string
	h    *Handler
}

func NewServer(h *Handler) Server {
	return Server{
		Port: fmt.Sprintf(":%s", os.Getenv("PORT")),
		h:    h,
	}
}

func (s Server) Run() {
	router := s.Setup()

	soso := &http.Server{
		Addr:    s.Port,
		Handler: router,
	}
	slog.Info("Port: " + soso.Addr)
	slog.Info("run server")
	ctx, cancel := context.WithCancel(context.Background())
	go func() { shutdown.HandleSignal(cancel) }()
	go func() {
		slog.Info("IM IN FUNC")
		if err := soso.ListenAndServe(); err != nil {
			slog.Error(err.Error())
			return
		}
	}()
	<-ctx.Done()
	slog.Info("shutting down server")
	ctxDone, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	if err := soso.Shutdown(ctxDone); err != nil {
		slog.Error(err.Error())
	}
}

func (s Server) Setup() *gin.Engine {
	router := gin.Default()

	router.POST("/ping", s.h.Ping)

	book := router.Group("/book")
	{
		book.POST("/", s.h.NewBook)
		book.PATCH("/", s.h.PATCHBook)
		book.GET("/", s.h.GetBook)
		book.GET("/:bookID", s.h.GetBook)
		book.DELETE("/", s.h.DeleteBook)
		book.POST("/cover", s.h.UploadCover)
		book.GET("/cover", s.h.GETCover)
		book.DELETE("/cover", s.h.DeleteCover)
	}

	return router
}
