package logger

import (
	"fmt"
	"log"
	"os"
)

type Logger struct {
	verbose bool
	logger  *log.Logger
}

func New(verbose bool) *Logger {
	return &Logger{
		verbose: verbose,
		logger:  log.New(os.Stdout, "[Decision Council] ", log.LstdFlags),
	}
}

func (l *Logger) Verbose(format string, v ...interface{}) {
	if l.verbose {
		fmt.Printf("[VERBOSE] "+format+"\n", v...)
	}
}

func (l *Logger) Info(format string, v ...interface{}) {
	fmt.Printf("[INFO] "+format+"\n", v...)
}

func (l *Logger) Error(format string, v ...interface{}) {
	fmt.Printf("[ERROR] "+format+"\n", v...)
}

func (l *Logger) Success(format string, v ...interface{}) {
	fmt.Printf("[SUCCESS] "+format+"\n", v...)
}
