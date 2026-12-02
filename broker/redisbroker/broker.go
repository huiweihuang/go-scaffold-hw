package redisbroker

import (
	"github.com/go-redis/redis/v8"
	"github.com/huiweihuang/go-scaffold-hw/broker"
	"github.com/huiweihuang/go-scaffold-hw/log"
)

func New(client *redis.Client) broker.Broker {
	bk := NewBroker(Client(client))

	if err := bk.Init(); err != nil {
		log.Errorf("rds init err %s", err.Error())
	}

	if err := bk.Connect(); err != nil {
		log.Errorf("rds err %s", err.Error())
	}

	return bk
}
