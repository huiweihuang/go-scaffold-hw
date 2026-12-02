package log

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)


type entryWrapper struct {
	entry *logrus.Entry
	c *gin.Context
	useJsonArg bool
}

func wrapEntry(entry *logrus.Entry, c *gin.Context, useJson bool) *entryWrapper {
	return &entryWrapper{entry: entry, c: c, useJsonArg: useJson}
}

func (e *entryWrapper) AddField(key string, value interface{}) {
	e.entry = e.entry.WithField(key, value)
}

func (e *entryWrapper) AddFields(fs Fields) {
	e.entry = e.entry.WithFields(logrus.Fields(fs))
}

func (e *entryWrapper) WithField(key string, value interface{}) ILogEntry {
	entry := e.entry.WithField(key, value)
	return wrapEntry(entry, e.c, e.useJsonArg)
}

func (e *entryWrapper) WithFields(fields Fields) ILogEntry {
	entry := e.entry.WithFields(logrus.Fields(fields))
	return wrapEntry(entry, e.c, e.useJsonArg)
}

func (e *entryWrapper) WithError(err error) ILogEntry {
	entry := e.entry.WithError(err)
	return wrapEntry(entry, e.c, e.useJsonArg)
}

func (e *entryWrapper) WithGin(c *gin.Context) ILogEntry {
	if e.c == c {
		return e
	}
	if e.c == nil {
		e.c = c
		return e
	} else {
		return wrapEntry(e.entry.WithContext(c.Request.Context()), c, e.useJsonArg)
	}
}

func (e *entryWrapper) WithContext(ctx context.Context) ILogEntry {
	entry := e.entry.WithContext(ctx)
	return wrapEntry(entry, e.c, e.useJsonArg)
}

func (e *entryWrapper) WithTime(t time.Time) ILogEntry {
	entry := e.entry.WithTime(t)
	return wrapEntry(entry, e.c, e.useJsonArg)
}

func (e *entryWrapper) UseJsonArg(useJson bool) ILogEntry {
	return wrapEntry(e.entry, e.c, useJson)
}

func (e *entryWrapper) Debugf(format string, args ...interface{}) {
	e.appendForGin(logrus.DebugLevel).Debugf(format, args...)
}

func (e *entryWrapper) Infof(format string, args ...interface{}) {
	e.appendForGin(logrus.InfoLevel).Infof(format, args...)
}

func (e *entryWrapper) Printf(format string, args ...interface{}) {
	e.appendForGin(logrus.InfoLevel).Printf(format, args...)
}

func (e *entryWrapper) Warnf(format string, args ...interface{}) {
	e.appendForGin(logrus.WarnLevel).Warnf(format, args...)
}

func (e *entryWrapper) Warningf(format string, args ...interface{}) {
	e.appendForGin(logrus.WarnLevel).Warningf(format, args...)
}

func (e *entryWrapper) Errorf(format string, args ...interface{}) {
	e.appendForGin(logrus.ErrorLevel).Errorf(format, args...)
}

func (e *entryWrapper) Fatalf(format string, args ...interface{}) {
	e.appendForGin(logrus.FatalLevel).Fatalf(format, args...)
}

func (e *entryWrapper) Panicf(format string, args ...interface{}) {
	e.appendForGin(logrus.PanicLevel).Panicf(format, args...)
}

func (e *entryWrapper) Debug(args ...interface{}) {
	e.log(logrus.DebugLevel, false, args...)
}

func (e *entryWrapper) Info(args ...interface{}) {
	e.log(logrus.InfoLevel, false, args...)
}

func (e *entryWrapper) Print(args ...interface{}) {
	e.log(logrus.InfoLevel, false, args...)
}

func (e *entryWrapper) Warn(args ...interface{}) {
	e.log(logrus.WarnLevel, false, args...)
}

func (e *entryWrapper) Warning(args ...interface{}) {
	e.log(logrus.WarnLevel, false, args...)
}

func (e *entryWrapper) Error(args ...interface{}) {
	e.log(logrus.ErrorLevel, false, args...)
}

func (e *entryWrapper) Fatal(args ...interface{}) {
	e.log(logrus.FatalLevel, false, args...)
}

func (e *entryWrapper) Panic(args ...interface{}) {
	e.log(logrus.PanicLevel, false, args...)
}

func (e *entryWrapper) Debugln(args ...interface{}) {
	e.log(logrus.DebugLevel, true, args...)
}

func (e *entryWrapper) Infoln(args ...interface{}) {
	e.log(logrus.InfoLevel, true, args...)
}

func (e *entryWrapper) Println(args ...interface{}) {
	e.log(logrus.InfoLevel, true, args...)
}

func (e *entryWrapper) Warnln(args ...interface{}) {
	e.log(logrus.WarnLevel, true, args...)
}

func (e *entryWrapper) Warningln(args ...interface{}) {
	e.log(logrus.WarnLevel, true, args...)
}

func (e *entryWrapper) Errorln(args ...interface{}) {
	e.log(logrus.ErrorLevel, true, args...)
}

func (e *entryWrapper) Fatalln(args ...interface{}) {
	e.log(logrus.FatalLevel, true, args...)
}

func (e *entryWrapper) Panicln(args ...interface{}) {
	e.log(logrus.PanicLevel, true, args...)
}

func (e *entryWrapper) appendForGin (level logrus.Level) *logrus.Entry {
	if e.entry.Logger.IsLevelEnabled(level) {
		if e.c != nil {
			fieldsSet, has := e.c.Get(extendLogFieldsKey)
			if has {
				fields := fieldsSet.(map[string]interface{})
				return e.entry.WithFields(fields)
			}
		} else if e.entry.Context != nil {
			fieldsSet := e.entry.Context.Value(extendLogFieldsKey)
			if fieldsSet != nil {
				fields, ok := fieldsSet.(map[string]interface{})
				if ok && fields != nil {
					return e.entry.WithFields(fields)
				}
			}
		}
	}
	return e.entry
}

func (e *entryWrapper) log(level logrus.Level, ln bool, args ...interface{}) {
	if e.entry.Logger.IsLevelEnabled(level) {
		entry := e.appendForGin(level)

		if e.useJsonArg {
			newArgs := make([]interface{}, 0, len(args))
			for _, a := range args {
				switch a.(type) {
				case string, int, uint64, uint, int8, int16, int32, uint16, uint8, uint32, float32, float64, bool,
					time.Time, time.Duration:
					newArgs = append(newArgs, a)
				default:
					aj, _ := json.Marshal(a)
					newArgs = append(newArgs, " " + string(aj))
				}
			}
			if ln {
				entry.Logln(level, newArgs...)
			} else {
				entry.Log(level, newArgs...)
			}
		} else if ln {
			entry.Logln(level, args...)
		} else {
			entry.Log(level, args...)
		}
	}
}

func AppendLogFields(c *gin.Context, key string, value string) {
	fieldsSet, has := c.Get(extendLogFieldsKey)
	var fields map[string]interface{}
	if !has {
		fields = make(map[string]interface{})
	} else {
		fields = fieldsSet.(map[string]interface{})
	}
	fields[key] = value
	c.Set(extendLogFieldsKey, fields)
}