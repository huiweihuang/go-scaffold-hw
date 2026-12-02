package pool

import (
	"context"
	"sync"
	"time"

	sdkLog "github.com/huiweihuang/go-scaffold-hw/log"
	amqp "github.com/rabbitmq/amqp091-go"
)

type IRMQClient interface {
	Publish(ctx context.Context, exchange, routingKey string, msg []byte, pushNackFunc func(*MsgDesc), options ...OptionPublish)
	Consumer(ctx context.Context, exchange, queue string, handleFunc func(context.Context, amqp.Delivery) error, options ...OptionConsume) error
	BatchConsumer(ctx context.Context, exchange, queue string, handleFunc func(context.Context, []amqp.Delivery) error, options ...OptionConsume) error
}

type comQueue struct {
	exchange, exchangeType, routingKey, queueName string     // queueName: 不为空就声明队列；exchangeType: 不为空就声明exchange
	needBind                                      bool       // needBind: 是否需要绑定queue，true时需要有queueName
	declareConfig                                 amqp.Table // declareConfig：指定超时时间，死信队列交换机
}

type MsgDesc struct {
	Ctx                      context.Context
	ctxCancel                context.CancelFunc
	comQueue                 comQueue
	Msg                      []byte
	expire, contentType, key string                 // expire: 过期时间;contentType: 默认text/plain;key: 消息类型
	retryInterval            time.Duration          // retryInterval: 发送失败重试时的时间间隔，默认1秒
	retryTimes               int                    // retryTimes 发送失败重试时的重试次数，默认1次
	pushNackFunc             func(*MsgDesc)         // publisher 重试后仍失败，调用这个未确认消息回调函数
	reliable                 bool                   // reliable: 是否接受ack确认
	confirm                  chan amqp.Confirmation // publisher
	comQueueDead             comQueue               // 死信队列配置
}

type ConsumerConf struct {
	comQueue
	prefetchCount, prefetchSize int  // prefetchCount: 一般10个消费者这个配置5; prefetchSize: 不用配置
	global                      bool // global 是否对连接对所有channel都生效
	tag                         string
	doneChan                    <-chan struct{}
	batchNumber                 int // 批量处理消息的数量
	// 批量处理消息的最大间隔时间，超过此时间就强制进行一次消息批量处理，即使积累的消息数量未能达到 batchNumber
	// 定时器的执行时间间隔为 batchInterval * 1/10
	batchInterval   time.Duration
	handleFunc      func(context.Context, amqp.Delivery) error   // consumer handle data func
	batchHandleFunc func(context.Context, []amqp.Delivery) error // batch consumer handle data func
}

type rmqClient struct {
	IPool
	Logger        sdkLog.ILogEntry
	declareStatus map[string]struct{}
	declareRWMux  sync.RWMutex
}

func NewRMQClient(pool IPool, log sdkLog.ILogEntry) IRMQClient {
	return &rmqClient{IPool: pool, Logger: log, declareStatus: make(map[string]struct{})}
}

type OptionConsume func(client *ConsumerConf)

func WithNeedBind(needBind bool) OptionConsume {
	return func(client *ConsumerConf) {
		client.needBind = needBind
	}
}

func WithRoutingKey(routingKey string) OptionConsume {
	return func(client *ConsumerConf) {
		client.routingKey = routingKey
	}
}

func WithExchangeType(exchangeType string) OptionConsume {
	return func(client *ConsumerConf) {
		client.exchangeType = exchangeType
	}
}

func WithConsumerTag(tag string) OptionConsume {
	return func(client *ConsumerConf) {
		client.tag = tag
	}
}

func WithPrefetchCount(prefetchCount int) OptionConsume {
	return func(client *ConsumerConf) {
		client.prefetchCount = prefetchCount
	}
}

func WithPrefetchSize(prefetchSize int) OptionConsume {
	return func(client *ConsumerConf) {
		client.prefetchSize = prefetchSize
	}
}

func WithGlobal(global bool) OptionConsume {
	return func(client *ConsumerConf) {
		client.global = global
	}
}

func WithDoneChan(done <-chan struct{}) OptionConsume {
	return func(client *ConsumerConf) {
		client.doneChan = done
	}
}

func WithBatchNumber(batchNumber int) OptionConsume {
	return func(client *ConsumerConf) {
		client.batchNumber = batchNumber
	}
}

func WithBatchInterval(batchInterval time.Duration) OptionConsume {
	return func(client *ConsumerConf) {
		client.batchInterval = batchInterval
	}
}
