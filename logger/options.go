package logger

import "log/slog"

type Options struct {
	IsDev          bool
	HasExternalLog bool
	LogLevel       string // See [slog.Level].
	// NewAdditionalHandler создаёт дополнительный обработчик с общими настройками логирования.
	NewAdditionalHandler func(*slog.HandlerOptions) slog.Handler
}
