package server

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"text/template"
	"time"

	_ "github.com/joho/godotenv/autoload"
	"go.uber.org/zap"
)

type Server struct {
	port          int
	logger        *zap.SugaredLogger
	templateCache map[string]*template.Template
}

func NewServer() *http.Server {
	logger, err := zap.NewProduction()
	if err != nil {
		panic("error instantiating logger")
	}
	defer logger.Sync()
	sugar := logger.Sugar()

	tCache, err := newTemplateCache()
	if err != nil {
		sugar.Fatal("cannot parse templates", err)
	}

	port, _ := strconv.Atoi(os.Getenv("PORT"))
	NewServer := &Server{
		port:          port,
		logger:        sugar,
		templateCache: tCache,
	}

	// Declare Server config
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", NewServer.port),
		Handler:      NewServer.RegisterRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server
}
