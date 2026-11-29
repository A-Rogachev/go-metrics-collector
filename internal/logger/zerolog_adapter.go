package logger

import (
	"github.com/rs/zerolog"
)

type ZerologAdapter struct {
	Logger *zerolog.Logger
}

func (l ZerologAdapter) Error(msg string) {
	event := l.Logger.Error()
	event.Msg(msg)
}

func (l ZerologAdapter) Info(msg string) {
	event := l.Logger.Info()
	event.Msg(msg)
}

func (l ZerologAdapter) Debug(msg string) {
	event := l.Logger.Info()
	event.Msg(msg)
}
