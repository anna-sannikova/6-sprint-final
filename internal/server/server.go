package server

import (
	"log"
	"net/http"
	"time"

	"6-SPRINT-FINAL/internal/handlers"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Server представляет HTTP‑сервер приложения
type Server struct {
	HTTPServer *http.Server
	Logger     *log.Logger
}

// NewServer создаёт и настраивает экземпляр сервера
func NewServer(logger *log.Logger) *Server {
	r := chi.NewRouter()

	// Middleware: логирование, восстановление после паник, таймеры
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// Регистрируем хендлеры через handlers.RegisterHandlers
	handlers.RegisterHandlers(r)

	// Создаём HTTP‑сервер с настройками
	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{
		HTTPServer: httpServer,
		Logger:     logger,
	}
}

// Start запуск сервера
func (s *Server) Start() error {
	s.Logger.Printf("Сервер запущен на %s", s.HTTPServer.Addr)
	return s.HTTPServer.ListenAndServe()
}

// Stop останавливает сервер
func (s *Server) Stop() error {
	s.Logger.Println("Остановка сервера...")
	return s.HTTPServer.Shutdown(nil)
}
