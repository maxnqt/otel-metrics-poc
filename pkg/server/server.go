package server

import (
	"net/http"
)

// New creates and configures an HTTP handler with optional middlewares.
// It returns a http.Server.
func New(opts ...Option) *http.Server {
	// Initialize default options
	defaultMux := http.NewServeMux()
	options := &Options{
		addr:    "8080",     // Default address
		handler: defaultMux, // Default handler
	}

	// Apply all provided options
	for _, opt := range opts {
		opt(options)
	}

	// Middlewares are applied in order of addition:
	// The first added middleware wraps the handler first,
	// and subsequent middlewares wrap the already-wrapped handler.
	handler := options.handler
	for _, middleware := range options.middlewares {
		handler = middleware(handler)
	}

	server := &http.Server{
		Addr:    options.addr,
		Handler: handler,
	}

	if options.readTimeout != 0 {
		server.ReadTimeout = options.readTimeout
	}
	if options.writeTimeout != 0 {
		server.WriteTimeout = options.writeTimeout
	}
	if options.idleTimeout != 0 {
		server.IdleTimeout = options.idleTimeout
	}

	return server
}
