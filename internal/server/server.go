package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	Logger *log.Logger
	Server *http.Server
}

func CreateServer(lg *log.Logger) *Server {

	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.HandleMain)
	mux.HandleFunc("/upload", handlers.HandleUpload)

	srv := http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     lg,
		ReadTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 10,
		IdleTimeout:  time.Second * 15,
	}

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		lg.Fatal(err)
	}

	return &Server{
		Logger: lg,
		Server: &srv,
	}
}
