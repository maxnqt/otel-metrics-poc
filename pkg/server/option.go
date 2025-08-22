package server

import (
	"net/http"
	"time"
)

// Options holds configuration for the server.
type Options struct {
	addr         string
	handler      http.Handler // Default handler.
	readTimeout  time.Duration
	writeTimeout time.Duration
	idleTimeout  time.Duration
	middlewares  []Middleware // Slice of middleware functions.
}

// Option defines a functional option for configuring Options.
type Option func(*Options)

// WithAddr provides an address that overwrites the server's default address.
func WithAddr(addr string) Option {
	return func(o *Options) {
		o.addr = addr
	}
}

// WithHandler provides a handler that overwrites the server's default handler.
func WithHandler(handler http.Handler) Option {
	return func(o *Options) {
		o.handler = handler
	}
}

// WithReadTimeout provides a ReadTimeout configuration for the server.
func WithReadTimeout(readTimeout time.Duration) Option {
	return func(o *Options) {
		o.readTimeout = readTimeout
	}
}

// WithWriteTimeout provides a WriteTimeout configuration for the server.
func WithWriteTimeout(writeTimeout time.Duration) Option {
	return func(o *Options) {
		o.writeTimeout = writeTimeout
	}
}

// WithIdleTimeout provides an IdleTimeout configuration for the server.
func WithIdleTimeout(idleTimeout time.Duration) Option {
	return func(o *Options) {
		o.idleTimeout = o.idleTimeout
	}
}

// WithMiddleware provides a middleware that gets added the slice of middleware functions.
// NewServer uses this option to wrap the handler with all provided middlewares.
func WithMiddleware(middleware Middleware) Option {
	return func(o *Options) {
		o.middlewares = append(o.middlewares, middleware)
	}
}
