package log

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const requestLogEntryKey = "_log_entry"
const extendLogFieldsKey = "_log_fields"

func logFormatter(entry ILogEntry, param gin.LogFormatterParams) ILogEntry {
	if param.Latency > time.Minute {
		// Truncate in a golang < 1.8 safe way
		param.Latency = param.Latency - param.Latency%time.Second
	}
	return entry.WithFields(Fields{
		"x_status":   param.StatusCode,
		"x_method":   param.Method,
		"x_path":     param.Path,
		"x_duration": strconv.FormatFloat(param.Latency.Seconds(), 'f', 3, 64),
		"x_clientip": param.ClientIP,
		"x_x":        "access",
	})
}

func LoggerMiddleware(notlogged ...string) gin.HandlerFunc {
	formatter := logFormatter

	var skip map[string]struct{}

	if length := len(notlogged); length > 0 {
		skip = make(map[string]struct{}, length)

		for _, path := range notlogged {
			skip[path] = struct{}{}
		}
	}

	return func(c *gin.Context) {
		// Start timer
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Set(requestLogEntryKey, WithGin(c))

		defer func() {
			// Log only when path is not being skipped
			if _, ok := skip[path]; !ok {
				param := gin.LogFormatterParams{
					Request: c.Request,
					Keys:    c.Keys,
				}

				// Stop timer
				param.TimeStamp = time.Now()
				param.Latency = param.TimeStamp.Sub(start)

				param.ClientIP = c.ClientIP()
				param.Method = c.Request.Method
				param.StatusCode = c.Writer.Status()
				param.ErrorMessage = c.Errors.ByType(gin.ErrorTypePrivate).String()

				param.BodySize = c.Writer.Size()

				if raw != "" {
					path = path + "?" + raw
				}

				param.Path = path
				if !strings.HasPrefix(param.Path, "/ping") {
					entryV, has := c.Get(requestLogEntryKey)
					var entry ILogEntry
					if !has || entryV == nil {
						entry = WithGin(c)
					} else {
						entry = entryV.(ILogEntry)
					}
					entry = formatter(entry, param)
					if param.StatusCode >= 500 {
						entry.Error(param.ErrorMessage)
					} else if param.StatusCode >= 400 {
						entry.Warn(param.ErrorMessage)
					} else {
						entry.Info(param.ErrorMessage)
					}
				}
			}
		}()

		// Process request
		c.Next()
	}
}

/**
 * 在当前请求日志中增加单个字段信息
 */
func AddField(c *gin.Context, key string, value interface{}) {
	entry, has := c.Get(requestLogEntryKey)
	if !has || entry == nil {
		c.Set(requestLogEntryKey, WithField(key, value))
	} else {
		c.Set(requestLogEntryKey, entry.(ILogEntry).WithField(key, value))
	}
}

/**
 * 在当前请求日志中增加字段信息
 */
func AddFields(c *gin.Context, fields Fields) {
	entry, has := c.Get(requestLogEntryKey)
	if !has || entry == nil {
		c.Set(requestLogEntryKey, WithFields(fields))
	} else {
		c.Set(requestLogEntryKey, entry.(ILogEntry).WithFields(fields))
	}
}

// GetAccessLogger 获取当前请求access的logger
func GetAccessLogger(c *gin.Context) ILogEntry {
	entry, has := c.Get(requestLogEntryKey)
	if has {
		return entry.(ILogEntry)
	}
	return WithGin(c)
}

// ApplyLogFieldsContext 将gin中携带的日志字段应用在context中返回新的context
func ApplyLogFieldsContext(ctx context.Context, c *gin.Context) context.Context {
	fieldsSet, has := c.Get(extendLogFieldsKey)
	if has {
		return context.WithValue(ctx, extendLogFieldsKey, fieldsSet)
	}
	return ctx
}
