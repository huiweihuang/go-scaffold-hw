package log

import (
	"context"
	stdLog "log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func WithField(key string, value interface{}) ILogEntry {
	return wrapEntry(logInstance.WithField(key, value), nil, false)
}

func WithFields(fields Fields) ILogEntry {
	return wrapEntry(logInstance.WithFields(logrus.Fields(fields)), nil, false)
}

func WithError(err error) ILogEntry {
	return wrapEntry(logInstance.WithError(err), nil, false)
}

func WithGin(c *gin.Context) ILogEntry {
	return wrapEntry(logInstance.WithContext(c.Request.Context()), c, false)
}

func WithContext(ctx context.Context) ILogEntry {
	return wrapEntry(logInstance.WithContext(ctx), nil, false)
}

func WithTime(t time.Time) ILogEntry {
	return wrapEntry(logInstance.WithTime(t), nil, false)
}

func Debugf(format string, args ...interface{}) {
	if logInstance == nil {
		stdLog.Printf(format, args...)
	} else {
		logInstance.Debugf(format, args...)
	}
}

func Infof(format string, args ...interface{}) {
	if logInstance == nil {
		stdLog.Printf(format, args...)
	} else {
		logInstance.Infof(format, args...)
	}
}

func Printf(format string, args ...interface{}) {
	if logInstance == nil {
		stdLog.Printf(format, args...)
	} else {
		logInstance.Printf(format, args...)
	}
}

func Warnf(format string, args ...interface{}) {
	if logInstance == nil {
		stdLog.Printf(format, args...)
	} else {
		logInstance.Warnf(format, args...)
	}
}

func Warningf(format string, args ...interface{}) {
	if logInstance == nil {
		stdLog.Printf(format, args...)
	} else {
		logInstance.Warningf(format, args...)
	}
}

func Errorf(format string, args ...interface{}) {
	if logInstance == nil {
		stdLog.Printf(format, args...)
	} else {
		logInstance.Errorf(format, args...)
	}
}

func Fatalf(format string, args ...interface{}) {
	if logInstance == nil {
		stdLog.Fatalf(format, args...)
	} else {
		logInstance.Fatalf(format, args...)
	}
}

func Panicf(format string, args ...interface{}) {
	if logInstance == nil {
		stdLog.Panicf(format, args...)
	} else {
		logInstance.Panicf(format, args...)
	}
}

func Debug(args ...interface{}) {
	if logInstance == nil {
		stdLog.Print(args...)
	} else {
		logInstance.Debug(args...)
	}
}

func Info(args ...interface{}) {
	if logInstance == nil {
		stdLog.Print(args...)
	} else {
		logInstance.Info(args...)
	}
}

func Print(args ...interface{}) {
	if logInstance == nil {
		stdLog.Print(args...)
	} else {
		logInstance.Print(args...)
	}
}

func Warn(args ...interface{}) {
	if logInstance == nil {
		stdLog.Print(args...)
	} else {
		logInstance.Warn(args...)
	}
}

func Warning(args ...interface{}) {
	if logInstance == nil {
		stdLog.Print(args...)
	} else {
		logInstance.Warning(args...)
	}
}

func Error(args ...interface{}) {
	if logInstance == nil {
		stdLog.Print(args...)
	} else {
		logInstance.Error(args...)
	}
}

func Fatal(args ...interface{}) {
	if logInstance == nil {
		stdLog.Fatal(args...)
	} else {
		logInstance.Fatal(args...)
	}
}

func Panic(args ...interface{}) {
	if logInstance == nil {
		stdLog.Panic(args...)
	} else {
		logInstance.Panic(args...)
	}
}

func Debugln(args ...interface{}) {
	if logInstance == nil {
		stdLog.Println(args...)
	} else {
		logInstance.Debugln(args...)
	}
}

func Infoln(args ...interface{}) {
	if logInstance == nil {
		stdLog.Println(args...)
	} else {
		logInstance.Infoln(args...)
	}
}

func Println(args ...interface{}) {
	if logInstance == nil {
		stdLog.Println(args...)
	} else {
		logInstance.Println(args...)
	}
}

func Warnln(args ...interface{}) {
	if logInstance == nil {
		stdLog.Println(args...)
	} else {
		logInstance.Warnln(args...)
	}
}

func Warningln(args ...interface{}) {
	if logInstance == nil {
		stdLog.Println(args...)
	} else {
		logInstance.Warningln(args...)
	}
}

func Errorln(args ...interface{}) {
	if logInstance == nil {
		stdLog.Println(args...)
	} else {
		logInstance.Errorln(args...)
	}
}

func Fatalln(args ...interface{}) {
	if logInstance == nil {
		stdLog.Fatalln(args...)
	} else {
		logInstance.Fatalln(args...)
	}
}

func Panicln(args ...interface{}) {
	if logInstance == nil {
		stdLog.Panicln(args...)
	} else {
		logInstance.Panicln(args...)
	}
}
