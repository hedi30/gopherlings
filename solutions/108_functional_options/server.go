// Go has no default arguments and no overloading. So how does a constructor
// take "addr, plus optionally a timeout, a logger, a limit..."? A popular
// answer is the FUNCTIONAL OPTIONS pattern (grpc, zap and many others use it):
//
//	type Option func(*Server)
//
//	func WithTimeout(d time.Duration) Option {
//		return func(s *Server) { s.timeout = d }
//	}
//
//	srv := server.New(":8080")                                  // all defaults
//	srv := server.New(":8080", server.WithTimeout(time.Second)) // override one
//
// New takes `opts ...Option` (variadic), fills in the defaults, and then
// applies each option in order. New options can be added later without
// breaking a single caller - that is the whole point.
//
// (The simpler alternative is a Config struct parameter, where the zero
// value means "default". Both are fine; know both.)
//
// server_test.go wants a WithMaxConns option, and it wants options to
// actually take effect. Fix New and add the missing option.

package server

import (
	"log/slog"
	"time"
)

// Server is a configurable (pretend) network server.
type Server struct {
	addr     string
	timeout  time.Duration
	maxConns int
	logger   *slog.Logger
}

// An Option configures a Server.
type Option func(*Server)

// WithTimeout sets how long a request may take. The default is 30s.
func WithTimeout(d time.Duration) Option {
	return func(s *Server) { s.timeout = d }
}

// WithLogger sets the logger. The default is slog.Default().
func WithLogger(l *slog.Logger) Option {
	return func(s *Server) { s.logger = l }
}

// WithMaxConns limits the number of simultaneous connections. The default
// is 100.
func WithMaxConns(n int) Option {
	return func(s *Server) { s.maxConns = n }
}

// New returns a Server listening on addr, configured by opts.
func New(addr string, opts ...Option) *Server {
	s := &Server{
		addr:     addr,
		timeout:  30 * time.Second,
		maxConns: 100,
		logger:   slog.Default(),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Addr returns the listen address.
func (s *Server) Addr() string { return s.addr }

// Timeout returns the request timeout.
func (s *Server) Timeout() time.Duration { return s.timeout }

// MaxConns returns the connection limit.
func (s *Server) MaxConns() int { return s.maxConns }

// Logger returns the logger.
func (s *Server) Logger() *slog.Logger { return s.logger }
