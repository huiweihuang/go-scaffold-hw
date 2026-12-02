package redisbroker

import (
	"context"
	"encoding/json"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/huiweihuang/go-scaffold-hw/broker"
	"github.com/huiweihuang/go-scaffold-hw/log"
)

type redisBroker struct {
	client *redis.Client
	opts   broker.Options
}

// NewBroker Redis Broker
// 实现原理 redis.list 主要命令 redis.lpush 和redis.brpop
func NewBroker(opts ...broker.Option) broker.Broker {
	options := broker.Options{
		Context: context.Background(),
	}

	for _, o := range opts {
		o(&options)
	}

	c, ok := options.Context.Value(redisClient{}).(*redis.Client)
	if !ok {
		panic("need redis client")
	}

	return redisBroker{
		client: c,
		opts:   broker.Options{},
	}
}

func (r redisBroker) Init(opts ...broker.Option) error {
	for _, o := range opts {
		o(&r.opts)
	}
	return nil
}

func (r redisBroker) Options() broker.Options {
	return r.opts
}

func (r redisBroker) Address() string {
	return r.client.Options().Addr
}

func (r redisBroker) Connect() error {
	return r.client.Ping(context.Background()).Err()
}

func (r redisBroker) Disconnect() error {
	//redis 不能关闭
	return nil
}

func (r redisBroker) Publish(ctx context.Context, topic string, m *broker.Message, opts ...broker.PublishOption) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	err = r.client.LPush(ctx, topic, data).Err()
	if err != nil {
		err = r.client.LPush(ctx, topic, data).Err()
	}
	return err
}

func (r redisBroker) Subscribe(ctx context.Context, topic string, h broker.Handler, opts ...broker.SubscribeOption) (broker.Subscriber, error) {
	subOpts := broker.SubscribeOptions{}
	for _, o := range opts {
		o(&subOpts)
	}

	state := make(chan bool, 1)
	state <- false

	go func() {
		for {
			b := <-state
			if b {
				break
			}
			r.subscribe(ctx, topic, h, r.client.BRPop(ctx, time.Second*30, topic))
			state <- false
		}
	}()

	return subscriber{
		topic: topic,
		opts:  subOpts,
		close: state,
	}, nil
}

func (r redisBroker) String() string {
	return "redis"
}

func (r redisBroker) subscribe(ctx context.Context, topic string, h broker.Handler, cmd *redis.StringSliceCmd) {
	if len(cmd.Val()) != 2 {
		return
	}

	var message broker.Message
	if err := json.Unmarshal([]byte(cmd.Val()[1]), &message); err != nil {
		log.Errorf("redis_Subscribe error %s content %s", err.Error(), cmd.Val()[1])
		return
	}

	if err := h(event{topic: topic, msg: &message}); err != nil {
		//错误放回队列
		if err := r.Publish(ctx, topic, &message); err != nil {
			log.Errorf("redis_Subscribe requeue error %s content %s", err.Error(), cmd.Val()[1])
		}
	}
}
