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
	"github.com/learnyoutube/white-label-chat/version"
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

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "api-gateway", "version": version.Version})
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
