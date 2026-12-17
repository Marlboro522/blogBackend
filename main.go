package main

import (
	"BlogBackend/loggers"
	"net/http"
	"os"
	"time"
)

func main() {
	mux := http.NewServeMux()
	server := &http.Server{
		Addr:         "127.0.0.1:7070",
		Handler:      loggers.RequestLogger(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}
	//Three end points.
	mux.HandleFunc("GET /api/posts", HandleMeta)
	mux.HandleFunc("GET /api/posts/{slug}", HandlePost)

	//logger
	logger := loggers.InitialzeLogger("serverLogger")
	if err := server.ListenAndServe(); err != nil {
		logger.Error("Something went wrong starting the server.")
		os.Exit(1)
	}
}
