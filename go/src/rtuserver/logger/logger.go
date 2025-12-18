package logger

import (
	"io"
	"log"
	"os"
)

var (
	ErrorLogger *log.Logger
	DebugLogger *log.Logger
	debugMode   bool
)

func InitLogger(logFile string, enableDebug bool) {
	debugMode = enableDebug

	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0666)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}

	ErrorLogger = log.New(io.MultiWriter(file), "[ERROR] ", log.Ldate|log.Ltime|log.Lmicroseconds|log.Lshortfile)
	DebugLogger = log.New(io.Discard, "[DEBUG] ", log.Ldate|log.Ltime|log.Lmicroseconds|log.Lshortfile)

	if debugMode {
		DebugLogger = log.New(io.MultiWriter(file), "[DEBUG] ", log.Ldate|log.Ltime|log.Lmicroseconds|log.Lshortfile)
	}
}
