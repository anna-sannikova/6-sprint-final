package handlers

import (
	"6-SPRINT-FINAL/internal/service"
	"io"
	"io/ioutil"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func RegisterHandlers(r *chi.Mux) {
	r.Get("/", IndexHandler)
	r.Post("/upload", ConvertHandler)
	r.Get("/health", HealthHandler)
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	data, err := ioutil.ReadFile("index.html")
	if err != nil {
		log.Printf("Ошибка чтения index.html: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	w.Write(data)
}

func ConvertHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseMultipartForm(10 << 20) // 10 MB лимит
	if err != nil {
		log.Printf("Ошибка парсинга формы: %v", err)
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("myFile")
	if err != nil {
		log.Printf("Файл не найден: %v", err)
		http.Error(w, "Файл не загружен", http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		log.Printf("Ошибка чтения файла: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	input := string(data)
	if input == "" {
		http.Error(w, "Пустой файл", http.StatusBadRequest)
		return
	}

	result, err := service.ConvertMorseOrText(input)
	if err != nil {
		log.Printf("Ошибка конвертации: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Указываем Content-Type и кодировку UTF-8 для корректного отображения
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))

}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "healthy"}`))
}
