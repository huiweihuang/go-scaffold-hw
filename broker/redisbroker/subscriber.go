package redisbroker

import (
	"github.com/huiweihuang/go-scaffold-hw/broker"
)

type subscriber struct {
	topic string
	opts  broker.SubscribeOptions
	close chan<- bool
}

func (s subscriber) Options() broker.SubscribeOptions {
	return s.opts
}

func (s subscriber) Topic() string {
	return s.topic
}

func (s subscriber) Unsubscribe() error {
	s.close <- true
	return nil
}
