package server

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/abed/blog/internal/config"
	"github.com/abed/blog/internal/server"
	"gorm.io/gorm"
)

type Server struct {
	config *config.Config
	db     *gorm.DB
}

func NewServer() *http.Server {
	cfg := config.LoadConfig()
	db := cfg.ConnectDB()

	srv := Server{
		config: cfg,
		db:     db,
	}
	port, _ := strconv.Atoi(srv.config.PORT)

	// Declare Server config
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      server.registerRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server
}
