package loggers

import (
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"
)

func InitialzeLogger(loggerType string) *slog.Logger {
	var logger *slog.Logger
	switch loggerType {
	case "serverLogger":
		// file, err := os.OpenFile("server-log.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		// we need a logger that can log info and above levels from this.
		logfile := &lumberjack.Logger{
			Filename:   "server-log.log",
			MaxBackups: 10,
			MaxAge:     28,
			Compress:   true,
			LocalTime:  true,
		}
		fileHandler := slog.NewJSONHandler(logfile, &slog.HandlerOptions{Level: slog.LevelInfo})
		stderrHandler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})
		infoHandler := slog.NewMultiHandler(fileHandler, stderrHandler)
		logger = slog.New(infoHandler)

	case "businessLogger":
		//This should be the logger for businesss functions.
		logfile := &lumberjack.Logger{
			Filename:   "business-log.log",
			MaxBackups: 10,
			MaxAge:     28,
			Compress:   true,
			LocalTime:  true,
		}
		fileHandler := slog.NewJSONHandler(logfile, &slog.HandlerOptions{Level: slog.LevelInfo})
		logger = slog.New(fileHandler)

	case "requestLogger":
		//This should be the logger for businesss functions.
		logfile := &lumberjack.Logger{
			Filename:   "request-log.log",
			MaxBackups: 10,
			MaxAge:     28,
			Compress:   true,
			LocalTime:  true,
		}
		fileHandler := slog.NewJSONHandler(logfile, &slog.HandlerOptions{Level: slog.LevelInfo})
		logger = slog.New(fileHandler)
	default:
		log.Panicf("Failed to initialize logger")
	}
	return logger

}

type spyWriter struct {
	http.ResponseWriter
	bytesWritten int
	statusCode   int
}

func (w *spyWriter) Write(p []byte) (int, error) {
	if w.statusCode == 0 {
		w.statusCode = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(p)
	w.bytesWritten += n
	return n, err
}
func (w *spyWriter) WriteHeader(statusCode int) {
	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestLog := InitialzeLogger("requestLogger")
		start := time.Now()

		clientIP := r.Header.Get("X-Real-IP")

		if clientIP == "" {
			clientIP = r.RemoteAddr
		}
		requestLog.Info("Request Received",
			"method", r.Method,
			"path", r.URL.Path,
			"client_ip", clientIP,
			"remote_addr", r.RemoteAddr,
			"user_agent", r.UserAgent(),
			"forwarded_for", r.Header.Get("X-Forwarded-For"),
		)

		modifiedResponse := &spyWriter{
			ResponseWriter: w,
		}
		next.ServeHTTP(modifiedResponse, r)

		attrs := []any{
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("response Sent", modifiedResponse.statusCode),
			slog.Int("response_body_bytes", modifiedResponse.bytesWritten),
			slog.Duration("duration", time.Duration(time.Since(start).Milliseconds())),
		}

		requestLog.Info("HTTP request completed",
			attrs...,
		)
	})
}
