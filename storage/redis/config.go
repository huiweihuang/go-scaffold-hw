package redis

import "time"

type Config struct {
	Host           string        `ini:"host"`
	Port           int           `ini:"port,default(6379)"`
	User           string        `ini:"user"`
	Password       string        `ini:"password"`
	Database       int           `ini:"database,default(0)"`
	ConnectTimeout time.Duration `ini:"connect_timeout,default(5s)"`
	ReadTimeout    time.Duration `ini:"read_timeout,default(3s)"`
	WriteTimeout   time.Duration `ini:"write_timeout,default(3s)"`
}
