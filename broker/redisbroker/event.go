package redisbroker

import "github.com/huiweihuang/go-scaffold-hw/broker"

type event struct {
	topic string
	msg   *broker.Message
}

func (e event) Topic() string {
	return e.topic
}

func (e event) Message() *broker.Message {
	return e.msg
}

func (e event) Ack() error {
	return nil
}
