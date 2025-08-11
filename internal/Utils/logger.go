package utils

import "log"

type Logger struct {
	verbose bool
	logger  *log.Logger
}

func NewLogger(verbose bool, logger *log.Logger) *Logger {
	return &Logger{
		verbose: verbose,
		logger:  logger,
	}
}

func (l *Logger) Log(format string, v ...interface{}) {
	if l.verbose {
		l.logger.Printf(format, v...)
	}
}
