package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {

	logger := log.New(os.Stdout, "GoSrv: ", log.Lshortfile|log.Ldate|log.Ltime)
	srv := server.CreateServer(logger)
	err := srv.Server.ListenAndServe()

	if err != nil {
		logger.Fatal(err)
	}

}
