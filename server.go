package main

import (
	"log/slog"
	"net/http"
)



type server struct {
	httpserver *http.Server
	logger *slog.Logger
}
func start() error {

}