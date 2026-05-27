package server

import (
	"log"
	"net/http"
	"time"

	"go_final_project/handlers"
	"go_final_project/pkg/api"
)

type Server struct {
	Logger     *log.Logger
	HTTPServer *http.Server
}

// запуск сервера
func Run(logger *log.Logger) error {
	api.Init()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			handlers.IndexHandler(w, r)
			return
		}
		handlers.StaticHandler().ServeHTTP(w, r)
	})

	serv := &http.Server{
		Addr:         ":7540",
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	logger.Printf("сервер запущен на http://localhost%s", serv.Addr)
	return serv.ListenAndServe()
}
