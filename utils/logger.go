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

// Infof logs a message with formatting
func (l *Logger) Infof(format string, v ...any) {
	l.infoLogger.Printf(format+"\n", v...)
}

// Successf logs a success message with formatting
func (l *Logger) Successf(format string, v ...any) {
	l.successLogger.Printf(format+"\n", v...)
}

// Warnf logs a warning message with formatting
func (l *Logger) Warnf(format string, v ...any) {
	l.warnLogger.Printf(format+"\n", v...)
}

// Errorf logs an error message with formatting
func (l *Logger) Errorf(format string, v ...any) {
	l.errorLogger.Printf(format+"\n", v...)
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
