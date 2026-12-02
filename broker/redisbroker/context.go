package redisbroker

import (
	"context"

	"github.com/huiweihuang/go-scaffold-hw/broker"
)

func setBrokerOption(k, v interface{}) broker.Option {
	return func(o *broker.Options) {
		if o.Context == nil {
			o.Context = context.Background()
		}
		o.Context = context.WithValue(o.Context, k, v)
	}
}
