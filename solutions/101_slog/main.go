// log/slog is Go's structured logger: a message plus key/value pairs that
// tools can parse, instead of a formatted string.
//
//	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))   // key=value lines
//	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))   // JSON lines
//	logger.Info("user logged in", "user", "ada", "attempts", 2)
//	logger.Info("user logged in", slog.String("user", "ada"))  // typed Attr form
//	reqLog := logger.With("request_id", id)  // attach fields to every later line
//
// Keys and values alternate, so an odd number of arguments is a bug - the
// orphan shows up as !BADKEY. `go vet` catches it for you.
//
// slog.HandlerOptions tune a handler:
//   - Level: the minimum level printed. The default is Info, so Debug lines
//     vanish until you lower it.
//   - ReplaceAttr: a hook that sees every attribute and may rewrite it, or
//     drop it by returning an empty slog.Attr{}. Top-level attributes have
//     len(groups) == 0; the built-in keys are slog.TimeKey, slog.LevelKey,
//     slog.MessageKey and slog.SourceKey.
//
// Libraries meant for others should accept a *slog.Logger (or use
// slog.Default()) rather than create their own.
//
// The expected output has no time= field (it would change on every run),
// includes the debug line, and has no !BADKEY. Fix the program.

package main

import (
	"errors"
	"log/slog"
	"os"
	"time"
)

func main() {
	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(groups) == 0 {
				return slog.Attr{}
			}
			return a
		},
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, opts))

	logger.Info("server starting", "port", 8080)

	reqLog := logger.With("request_id", "r-42")
	reqLog.Debug("cache miss", "key", "user:7")
	reqLog.Warn("slow query", slog.Duration("took", 1500*time.Millisecond), slog.String("table", "users"))
	reqLog.Error("request failed", "status", 500, "err", errors.New("db: connection refused"))
}
