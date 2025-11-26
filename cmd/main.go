package main

import (
	"6-SPRINT-FINAL/internal/server"
	"log"
)

func main() {
	logger := log.New(log.Writer(), "server: ", log.LstdFlags)

	srv := server.NewServer(logger)

	if err := srv.Start(); err != nil {
		logger.Fatalf("Ошибка при запуске сервера: %v", err)
	}
}
