package api

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/learnyoutube/white-label-chat/pkg/rpcli"
	"github.com/learnyoutube/white-label-chat/version"
	"google.golang.org/grpc"
)

func Start(ctx context.Context, cfg *Config) error {
	if cfg.API.ListenIP == "" {
		cfg.API.ListenIP = "0.0.0.0"
	}
	if cfg.API.Port == 0 {
		cfg.API.Port = 10000
	}
	if cfg.API.Mode != "" {
		gin.SetMode(cfg.API.Mode)
	}
	if cfg.RPCTargets.Message == "" {
		cfg.RPCTargets.Message = "127.0.0.1:11003"
	}

	messageConn, err := grpc.DialContext(ctx, cfg.RPCTargets.Message, grpc.WithInsecure())
	if err != nil {
		return err
	}
	defer messageConn.Close()
	messageClient := rpcli.NewMessageClient(messageConn)

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "api-gateway", "version": version.Version})
	})
	router.GET("/messages/ping", func(c *gin.Context) {
		resp, err := messageClient.Ping(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, resp.AsMap())
	})

	server := &http.Server{
		Addr:              net.JoinHostPort(cfg.API.ListenIP, strconv.Itoa(cfg.API.Port)),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		fmt.Printf("api-gateway listening on %s\n", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	case err := <-errCh:
		return err
	}
}
