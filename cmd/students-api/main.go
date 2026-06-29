package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/SOURAVi0001/students-api/internal/config"
	"github.com/SOURAVi0001/students-api/internal/http/handlers/student"
	"github.com/SOURAVi0001/students-api/internal/storage/sqlite"
)

func main() {
	fmt.Println("Welcome to students api")
	// load config
	cfg := config.MustLoad()

	// databse setup
	storage, err := sqlite.New(cfg)
	if err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
	slog.Info("Storage Intilised", slog.String("storage", cfg.StoragePath), slog.String("env", cfg.Env))

	// setup router
	router := http.NewServeMux()
	router.HandleFunc("POST /api/student", student.New(storage))

	router.HandleFunc("GET /api/student/{id}", student.GetByID(storage))
	router.HandleFunc("GET /api/students", student.GetList(storage))
	router.HandleFunc("PUT /api/student/{id}", student.UpdateStudent(storage))
	// router.HandleFunc("DELETE /api/student", student.New())

	server := http.Server{
		Addr:    cfg.HTTPServer.Addr,
		Handler: router,
	}
	slog.Info("server started at :", slog.String("addr", cfg.HTTPServer.Addr))

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Fatalf("failed to start server: %v", err)
		}
	}()
	<-done
	slog.Info("Shuting down the server")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = server.Shutdown(ctx)
	if err != nil {
		slog.Error("failed to shutdown server", slog.String("error", err.Error()))
	}
	slog.Info("server shutdown successfully")

	// setup server

}
