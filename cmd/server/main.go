package main

import (
	"net/http"
	"os"
)

func main() {
	logger := InitLogger()
	db := InitDB(logger)
	handler := InitRoutes(db, logger)

	httpAddr := os.Getenv("HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = ":8080"
	}

	logger.Log("msg", "HTTP server started", "addr", httpAddr)
	if err := http.ListenAndServe(httpAddr, handler); err != nil {
		logger.Log("msg", "HTTP server error", "err", err)
		os.Exit(1)
	}
}
