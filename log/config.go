package log

import "time"

type Config struct {
	Output          string        `ini:"output,default(stdout)"`
	Level           string        `ini:"level,default(info)"`
	Formatter       string        `ini:"formatter,default(text)"`
	DisableColors   bool          `ini:"disable_colors,default(true)"`
	TimestampFormat string        `ini:"timestamp_format,default(2006/01/02 15:04:05 CST)"`
	Rotate          bool          `ini:"rotate,default(false)"`
	MaxAge          time.Duration `ini:"max_age,default(7d)"`
	RotationTime    time.Duration `ini:"rotation_time,default(1d)"`
}