package log

import "time"

var __defaultLogger ILogEntry = nil

func Default() ILogEntry {
	if __defaultLogger == nil {
		logger := NewLogger(Config{
			Output:    "stdout",
			Level:     "debug",
			Formatter: "json",
		})
		__defaultLogger = wrapEntry(logger.WithTime(time.Now()), nil, true)
	}
	return __defaultLogger
}
