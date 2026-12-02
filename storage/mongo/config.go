package mongo

type Config struct {
	AppName  string `json:"app_name" ini:"app_name"`
	DSN      string `json:"dsn" ini:"dsn"`
	Max      uint64 `json:"max" ini:"max"`
	Idle     uint64 `json:"idle" ini:"idle"`
	Lifetime int    `json:"lifetime" ini:"lifetime"`
	Database string `json:"database" ini:"database"`
}
