package connector

import "time"

type DatabaseConfig struct {
	Type            string        `ini:"type,default(mysql)"`
	Host            string        `ini:"host"`
	Port            int           `ini:"port,default(3306)"`
	User            string        `ini:"user"`
	Password        string        `ini:"password"`
	Database        string        `ini:"database"`
	Charset         string        `ini:"charset,default(utf8)"`
	ParseTime       bool          `ini:"parse_time,default(true)"`
	TimeLoc         string        `ini:"time_loc,default(Local)"`
	TimeZone        string        `ini:"time_zone,default(Asia/Shanghai)"`
	MaxIdleConns    int           `ini:"max_idle_conns"`
	MaxOpenConns    int           `ini:"max_open_conns"`
	ConnMaxLifeTime time.Duration `ini:"conn_max_lifetime,default(5m)"`
	LogLevel        int           `ini:"log_level,default(2)"`
	LogDebugMode    bool          `ini:"log_debug_mode,default(false)"`
	SlowThreshold   time.Duration `ini:"slow_threshold_time,default(200ms)"`
}
