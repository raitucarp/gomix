package gomix

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
	"time"
)

// requestLogSettings are what RequestLog is told.
type requestLogSettings struct {
	logger  *slog.Logger
	skipped []LocationPath
}

// RequestLogOption changes what RequestLog writes.
type RequestLogOption func(settings *requestLogSettings)

// requestLoggerKey keeps a request's logger in its context.
type requestLoggerKey struct{}

// RequestLog writes a structured entry to logger for every request the
// app answers, once answered: its method, path, status, size, duration,
// client address and identifier, at Info, at Warn for a client's mistake
// (4xx) and at Error for the server's (5xx). The identifier, taken from
// X-Request-Id or made, goes back in the response's header, and
// LoggerOf gives handlers a logger that writes it with every entry.
//
//	App(RequestLog(slog.New(slog.NewJSONHandler(os.Stdout, nil))), Web(...))
func RequestLog(logger *slog.Logger, options ...RequestLogOption) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			settings := requestLogSettings{logger: logger}
			for _, option := range options {
				option(&settings)
			}
			app.logger = logger
			app.addLayer(layerLogging, requestLogLayer(settings))
		}
	}
}

// RequestLogSkips writes no entry for the requests at paths, such as a
// health check a load balancer asks for every few seconds.
func RequestLogSkips(paths ...LocationPath) RequestLogOption {
	return func(settings *requestLogSettings) { settings.skipped = append(settings.skipped, paths...) }
}

// requestLogLayer logs each request once it is answered.
func requestLogLayer(settings requestLogSettings) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			started := time.Now()
			request, identifier := withRequestID(request)
			writer.Header().Set(string(HeaderRequestID), identifier)
			logger := settings.logger.With(slog.String("request_id", identifier))
			request = request.WithContext(context.WithValue(request.Context(), requestLoggerKey{}, logger))
			response := &recordedResponse{ResponseWriter: writer}
			next.ServeHTTP(response, request)
			if slices.Contains(settings.skipped, LocationPath(request.URL.Path)) {
				return
			}
			status := response.finalStatus()
			level := slog.LevelInfo
			switch {
			case status >= 500:
				level = slog.LevelError
			case status >= 400:
				level = slog.LevelWarn
			}
			logger.LogAttrs(request.Context(), level, "request",
				slog.String("method", request.Method),
				slog.String("path", request.URL.Path),
				slog.Int("status", status),
				slog.Int64("bytes", response.written),
				slog.Duration("duration", time.Since(started)),
				slog.String("client", ClientAddress()(request)),
			)
		})
	}
}

// LoggerOf is the logger for the request from answers, which writes the
// request's identifier with every entry: the app's RequestLog logger, or
// slog's default without one.
func LoggerOf(from requested) *slog.Logger {
	if logger, found := from.Request().Context().Value(requestLoggerKey{}).(*slog.Logger); found {
		return logger
	}
	return slog.Default()
}
