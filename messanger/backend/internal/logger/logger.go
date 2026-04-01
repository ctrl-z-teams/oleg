package logger

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"time"
)

type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
	FATAL
)

var levelNames = map[Level]string{
	DEBUG: "DEBUG",
	INFO:  "INFO",
	WARN:  "WARN",
	ERROR: "ERROR",
	FATAL: "FATAL",
}

var levelColors = map[Level]string{
	DEBUG: "\033[36m", // Cyan
	INFO:  "\033[32m", // Green
	WARN:  "\033[33m", // Yellow
	ERROR: "\033[31m", // Red
	FATAL: "\033[35m", // Magenta
}

const colorReset = "\033[0m"

type Logger struct {
	level      Level
	output     io.Writer
	useColors  bool
	showCaller bool
}

var defaultLogger *Logger

func init() {
	defaultLogger = New(INFO, os.Stdout, true, true)
}

func New(level Level, output io.Writer, useColors bool, showCaller bool) *Logger {
	return &Logger{
		level:      level,
		output:     output,
		useColors:  useColors,
		showCaller: showCaller,
	}
}

func SetLevel(level Level) {
	defaultLogger.level = level
}

func SetOutput(output io.Writer) {
	defaultLogger.output = output
}

func (l *Logger) log(level Level, format string, args ...interface{}) {
	if level < l.level {
		return
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05.000")
	levelStr := levelNames[level]
	message := fmt.Sprintf(format, args...)

	var logLine string
	if l.useColors {
		color := levelColors[level]
		logLine = fmt.Sprintf("%s [%s%s%s]", timestamp, color, levelStr, colorReset)
	} else {
		logLine = fmt.Sprintf("%s [%s]", timestamp, levelStr)
	}

	if l.showCaller && level >= WARN {
		_, file, line, ok := runtime.Caller(2)
		if ok {
			parts := strings.Split(file, "/")
			file = parts[len(parts)-1]
			logLine += fmt.Sprintf(" %s:%d", file, line)
		}
	}

	logLine += " " + message + "\n"

	l.output.Write([]byte(logLine))

	if level == FATAL {
		os.Exit(1)
	}
}

func (l *Logger) Debug(format string, args ...interface{}) {
	l.log(DEBUG, format, args...)
}

func (l *Logger) Info(format string, args ...interface{}) {
	l.log(INFO, format, args...)
}

func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(WARN, format, args...)
}

func (l *Logger) Error(format string, args ...interface{}) {
	l.log(ERROR, format, args...)
}

func (l *Logger) Fatal(format string, args ...interface{}) {
	l.log(FATAL, format, args...)
}

// Global functions
func Debug(format string, args ...interface{}) {
	defaultLogger.log(DEBUG, format, args...)
}

func Info(format string, args ...interface{}) {
	defaultLogger.log(INFO, format, args...)
}

func Warn(format string, args ...interface{}) {
	defaultLogger.log(WARN, format, args...)
}

func Error(format string, args ...interface{}) {
	defaultLogger.log(ERROR, format, args...)
}

func Fatal(format string, args ...interface{}) {
	defaultLogger.log(FATAL, format, args...)
}

func Printf(format string, args ...interface{}) {
	defaultLogger.log(INFO, format, args...)
}

func Println(args ...interface{}) {
	defaultLogger.log(INFO, fmt.Sprint(args...))
}

func Fatalf(format string, args ...interface{}) {
	defaultLogger.log(FATAL, format, args...)
}

// SetupFromEnv configures logger from environment variables
func SetupFromEnv() {
	logLevel := os.Getenv("LOG_LEVEL")
	switch strings.ToUpper(logLevel) {
	case "DEBUG":
		SetLevel(DEBUG)
	case "INFO":
		SetLevel(INFO)
	case "WARN":
		SetLevel(WARN)
	case "ERROR":
		SetLevel(ERROR)
	default:
		SetLevel(INFO)
	}

	logFile := os.Getenv("LOG_FILE")
	if logFile != "" {
		file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err == nil {
			multiWriter := io.MultiWriter(os.Stdout, file)
			SetOutput(multiWriter)
		}
	}
}
