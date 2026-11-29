package logger

import (
	"github.com/rs/zerolog"
)

type ZerologAdapter struct {
	Logger *zerolog.Logger
}

func (l ZerologAdapter) Error() Event {
	return l.Logger.Error()
}

func (l ZerologAdapter) Info() Event {
	return l.Logger.Info()
}

func (l ZerologAdapter) Debug() Event {
	return l.Logger.Info()
}
