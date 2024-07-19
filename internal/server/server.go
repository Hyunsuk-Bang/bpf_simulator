package server

import (
	"bpf-simulator/internal/models"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"text/template"
	"time"

	cmap "github.com/orcaman/concurrent-map/v2"

	_ "github.com/joho/godotenv/autoload"
	"go.uber.org/zap"
)

type Server struct {
	port          int
	logger        *zap.SugaredLogger
	templateCache map[string]*template.Template
	userModels    *models.UserModel
	bpfSimLogs    *models.BpfSimLogModel
	caperCache    cmap.ConcurrentMap[string, string]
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

	port, err := strconv.Atoi(os.Getenv("PORT"))
	if err != nil {
		port = 8080
	}

	db, err := openDB("dsn")
	if err != nil {
		log.Fatal("cannot open database")
	}

	caperCache := cmap.New[string]()

	NewServer := &Server{
		port:          port,
		logger:        sugar,
		templateCache: tCache,
		userModels:    &models.UserModel{db},
		bpfSimLogs:    &models.BpfSimLogModel{db},
		caperCache:    caperCache,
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

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
