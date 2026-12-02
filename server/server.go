package server

type Server interface {
	Init(...Option) error
	Options() Options
	Start() error
	Stop() error
	String() string
}

type Option func(*Options)
