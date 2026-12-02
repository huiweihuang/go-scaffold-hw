package redisbroker

import (
	"github.com/go-redis/redis/v8"
	"github.com/huiweihuang/go-scaffold-hw/broker"
)

type redisClient struct{}

func Client(rds *redis.Client) broker.Option {
	return setBrokerOption(redisClient{}, rds)
}
