package es

import "time"

type Config struct {
	Host                string        `ini:"host"`
	User                string        `ini:"user"`
	Password            string        `ini:"password"`
	Index               string        `ini:"index"`
	HealthcheckInterval time.Duration `ini:"healthcheck_interval,default(60s)"`
}
