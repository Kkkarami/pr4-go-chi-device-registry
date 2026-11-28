package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"pr4-go-chi-device-registry/internal/handler"
	"pr4-go-chi-device-registry/internal/repository"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		next.ServeHTTP(w, r)

		log.Printf(
			"[HTTP] %s %s | %s | %s",
			r.Method,
			r.URL.Path,
			time.Since(start),
			r.RemoteAddr,
		)
	})
}

func main() {
	deviceRepo := repository.NewMemoryDeviceRepository()
	deviceHandler := handler.NewDeviceHandler(deviceRepo)

	router := chi.NewRouter()
	router.Use(loggingMiddleware)

	router.Route("/api/v1/devices", func(r chi.Router) {
		r.Get("/", deviceHandler.GetAll)
		r.Post("/", deviceHandler.Create)

		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", deviceHandler.GetByID)
			r.Put("/", deviceHandler.Update)
			r.Delete("/", deviceHandler.Delete)
		})
	})

	server := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("[СЕРВЕР] Ініціалізація сховища даних (sync.RWMutex: active)")
	log.Println("[СЕРВЕР] Middleware підключено: Logger")
	log.Println("[СЕРВЕР] Маршрути Chi змонтовано на префіксі /api/v1/devices")
	log.Println("[СЕРВЕР] HTTP-сервер запущено на порту :8080")

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}