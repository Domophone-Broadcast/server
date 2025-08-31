package utils

import (
	"log"
	"os"
)

const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
)

type Logger struct {
	infoLogger    *log.Logger
	successLogger *log.Logger
	warnLogger    *log.Logger
	errorLogger   *log.Logger
}

// NewLogger creates a new logger with a specified prefix
func NewLogger(prefix string) *Logger {
	return &Logger{
		infoLogger:    log.New(os.Stdout, "["+prefix+"] "+ColorBlue+"[INFO] "+ColorReset, log.LstdFlags),
		successLogger: log.New(os.Stdout, "["+prefix+"] "+ColorGreen+"[SUCCESS] "+ColorReset, log.LstdFlags),
		warnLogger:    log.New(os.Stdout, "["+prefix+"] "+ColorYellow+"[WARNING] "+ColorReset, log.LstdFlags),
		errorLogger:   log.New(os.Stderr, "["+prefix+"] "+ColorRed+"[ERROR] "+ColorReset, log.LstdFlags),
	}
}

func (l *Logger) Info(v ...any) {
	l.infoLogger.Println(v...)
}

func (l *Logger) Success(v ...any) {
	l.successLogger.Println(v...)
}

func (l *Logger) Warn(v ...any) {
	l.warnLogger.Println(v...)
}

func (l *Logger) Error(v ...any) {
	l.errorLogger.Println(v...)
}
