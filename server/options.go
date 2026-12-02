package server

import (
	"context"
)

type Options struct {
	Name    string
	Address string
	Context context.Context
}

func newOptions(opt ...Option) Options {
	opts := Options{}

	for _, o := range opt {
		o(&opts)
	}
	return opts
}

func Name(n string) Option {
	return func(o *Options) {
		o.Name = n
	}
}

func Address(a string) Option {
	return func(o *Options) {
		o.Address = a
	}
}

func Context(ctx context.Context) Option {
	return func(o *Options) {
		o.Context = ctx
	}
}
