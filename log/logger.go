package log

import (
	"io"
	stdLog "log"
	"os"
	"strings"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"github.com/sirupsen/logrus"
)

var logInstance *logrus.Logger

type Level uint32

const (
	// PanicLevel level, highest level of severity. Logs and then calls panic with the
	// message passed to Debug, Info, ...
	PanicLevel Level = iota
	// FatalLevel level. Logs and then calls `logger.Exit(1)`. It will exit even if the
	// logging level is set to Panic.
	FatalLevel
	// ErrorLevel level. Logs. Used for errors that should definitely be noted.
	// Commonly used for hooks to send errors to an error tracking service.
	ErrorLevel
	// WarnLevel level. Non-critical entries that deserve eyes.
	WarnLevel
	// InfoLevel level. General operational entries about what's going on inside the
	// application.
	InfoLevel
	// DebugLevel level. Usually only enabled when debugging. Very verbose logging.
	DebugLevel
	// TraceLevel level. Designates finer-grained informational events than the Debug.
	TraceLevel
)

func parseLevel(levelStr string) logrus.Level {
	switch strings.ToLower(levelStr) {
	case "info":
		return logrus.InfoLevel
	case "error":
		return logrus.ErrorLevel
	case "debug":
		return logrus.DebugLevel
	case "warn":
	case "warning":
		return logrus.WarnLevel
	case "fatal":
		return logrus.FatalLevel
	case "panic":
		return logrus.PanicLevel
	case "trace":
		return logrus.TraceLevel
	}
	return logrus.InfoLevel
}

func Init(conf Config) {
	logInstance = NewLogger(conf)
}

func NewLogger(conf Config) *logrus.Logger {
	var out io.Writer
	var formatter logrus.Formatter
	supportColor := true
	if conf.Output == "stdout" {
		out = os.Stdout
	} else if conf.Output == "stderr" {
		out = os.Stderr
	} else if conf.Rotate {
		supportColor = false
		rlog, err := rotatelogs.New(
			conf.Output,
			rotatelogs.WithMaxAge(conf.MaxAge),
			rotatelogs.WithRotationTime(conf.RotationTime),
		)
		if err != nil {
			stdLog.Fatalln("log init error. ", err, conf)
		}
		out = rlog
	} else {
		supportColor = false
		fw, err := os.OpenFile(conf.Output, os.O_CREATE|os.O_RDWR|os.O_APPEND, os.ModeAppend|os.ModePerm)
		if err != nil {
			stdLog.Fatalln("log init error. ", err, conf)
		}
		out = fw
	}

	fieldMap := logrus.FieldMap{
		logrus.FieldKeyTime:  "x_date",
		logrus.FieldKeyLevel: "x_level",
		logrus.FieldKeyMsg:   "x_msg",
	}
	if conf.Formatter == "json" {
		formatter = &logrus.JSONFormatter{
			DisableTimestamp: false,
			TimestampFormat:  conf.TimestampFormat,
			FieldMap:         fieldMap,
		}
	} else {
		formatter = &logrus.TextFormatter{
			DisableColors:   !supportColor || conf.DisableColors,
			FullTimestamp:   true,
			TimestampFormat: conf.TimestampFormat,
			FieldMap:        fieldMap,
		}
	}

	l := logrus.New()
	l.SetOutput(out)
	l.SetFormatter(formatter)
	l.SetLevel(parseLevel(conf.Level))
	l.AddHook(NewTraceHook())
	return l
}

func Logger() *logrus.Logger {
	return logInstance
}

func Exit(code int) {
	logrus.Exit(code)
}
