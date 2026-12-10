package pkg

import (
	"fmt"
	"log"
	"log/slog"
	"os"
)

type Logger struct {
	IsDebug bool
}

func NewLogger(isDebug bool) *Logger {
	return &Logger{IsDebug: isDebug}
}

func (l *Logger) Debug(format string, v ...interface{}) {
	if l.IsDebug {
		format = fmt.Sprintf("[debug] %s\n", format)
		_ = log.Output(2, fmt.Sprintf(format, v...))
	}
}

func (l *Logger) Warning(format string, v ...interface{}) {
	format = fmt.Sprintf("WARNING: %s\n", format)
	_, _ = fmt.Fprintf(os.Stderr, format, v...)
}

func (l *Logger) Information(format string, v ...interface{}) {
	format = fmt.Sprintf("INFO: %s\n", format)
	_, _ = fmt.Fprintf(os.Stdout, format, v...)
}

// HelmLogHandler returns the slog handler for the helm SDK's own logging. Helm v3 took a printf-style func that was
// only called for debug output; helm v4 logs through slog instead. To keep the plugin's output unchanged, helm's
// messages are discarded unless debug is enabled, and then written to stderr at every level, without timestamps.
func (l *Logger) HelmLogHandler() slog.Handler {
	if !l.IsDebug {
		return slog.DiscardHandler
	}
	return slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelDebug,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	})
}
