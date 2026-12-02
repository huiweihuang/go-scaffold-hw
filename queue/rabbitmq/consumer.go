package pool

import (
	"context"
	"errors"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/huiweihuang/go-scaffold-hw/utils"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

func (amq *rmqClient) Consumer(ctx context.Context, exchange, queueName string, handleFunc func(context.Context, amqp.Delivery) error, options ...OptionConsume) error {
	id, _ := uuid.NewUUID()
	conf := ConsumerConf{
		comQueue: comQueue{
			exchange:  exchange,
			queueName: queueName,
		},
		prefetchCount: 5,
		handleFunc:    handleFunc,
		tag:           "consumer.tag." + strings.ReplaceAll(id.String(), "-", ""),
	}
	for _, option := range options {
		option(&conf)
	}

	var (
		msgs <-chan amqp.Delivery
		err  error
	)

	for {
		session, _ := amq.IPool.GetAliveSession()

		msgs, err = amq.getConsumeChan(ctx, session, conf)
		if err != nil {
			return err
		}

		for d := range msgs {
			select {
			case <-conf.doneChan:
				return nil
			default:
			}
			_ctx := utils.GetContext(ctx, "")
			amq.Logger.Info(_ctx, "received a message",
				"consumerTag", d.ConsumerTag,
				"messageID", d.MessageId,
				"routingKey", d.RoutingKey,
				"body", string(d.Body))

			f := func() {
				var e error
				defer func() {
					if pErr := recover(); pErr != nil {
						e = errors.New(string(debug.Stack()))
						amq.Logger.Error(_ctx, "panic", "error", e)
					}
					amq.handleAck(_ctx, d, e)
				}()
				e = conf.handleFunc(_ctx, d)
			}
			f()
		}
		amq.IPool.Set(session)
	}
}

func (amq *rmqClient) BatchConsumer(ctx context.Context, exchange, queueName string, handleFunc func(context.Context, []amqp.Delivery) error, options ...OptionConsume) error {
	id, _ := uuid.NewUUID()
	conf := ConsumerConf{
		comQueue: comQueue{
			exchange:  exchange,
			queueName: queueName,
		},
		prefetchCount:   5,
		batchNumber:     10,
		batchInterval:   time.Second * 1,
		batchHandleFunc: handleFunc,
		tag:             "consumer.tag." + strings.ReplaceAll(id.String(), "-", ""),
	}
	for _, option := range options {
		option(&conf)
	}

	var (
		msgs <-chan amqp.Delivery
		err  error

		chunk     []amqp.Delivery
		chunkLock sync.Mutex
		lastTime  time.Time
	)

	for {
		session, _ := amq.IPool.GetAliveSession()

		msgs, err = amq.getConsumeChan(ctx, session, conf)
		if err != nil {
			return err
		}

		f := func() {
			// 注意，函数内部会对 chunk 进行处理，为了保障并发安全，需要先在上层加锁
			_ctx := utils.GetContext(ctx, "")

			var e error
			defer func() {
				if pErr := recover(); pErr != nil {
					e = errors.New(string(debug.Stack()))
					amq.Logger.Error(_ctx, "panic", "error", e)
				}
				if cl := len(chunk); cl > 0 {
					amq.batchHandleAck(_ctx, chunk[cl-1], e) // TODO 批量处理 待观察
				}

				chunk = nil
				lastTime = time.Now()
			}()

			e = conf.batchHandleFunc(_ctx, chunk)
		}

		// 每隔100ms检查一次是否要主动处理列表中积累的消息
		// 避免列表中的消息数量长时间未达到批处理的阈值而造成消息未能及时处理的问题
		ticker := time.NewTicker(conf.batchInterval / 10)
		go func() {
			defer func() {
				if err := recover(); err != nil {
					e := errors.New(string(debug.Stack()))
					amq.Logger.Error(ctx, "panic", "error", e)
				}
			}()

			for t := range ticker.C {
				if t.After(lastTime.Add(conf.batchInterval)) {
					chunkLock.Lock()
					if cl := len(chunk); cl > 0 {
						amq.Logger.Info(ctx, "ticker consumer",
							"chunkLength", cl,
							"lastTime", lastTime,
							"currentTime", t,
						)
						f()
					}
					chunkLock.Unlock()
				}
			}
		}()

		for d := range msgs {
			select {
			case <-conf.doneChan:
				return nil
			default:
			}

			_ctx := utils.GetContext(ctx, "")
			amq.Logger.Info(_ctx, "received a message",
				"consumerTag", d.ConsumerTag,
				"messageID", d.MessageId,
				"routingKey", d.RoutingKey,
				"body", string(d.Body))

			chunkLock.Lock()
			chunk = append(chunk, d)
			if cl := len(chunk); cl >= conf.batchNumber {
				amq.Logger.Info(ctx, "batch consumer",
					"chunkLength", cl,
				)
				f()
			}
			chunkLock.Unlock()

		}
		ticker.Stop()
		amq.IPool.Set(session)
	}
}

func (amq *rmqClient) getConsumeChan(ctx context.Context, session *Session, conf ConsumerConf) (<-chan amqp.Delivery, error) {
	var (
		msgs <-chan amqp.Delivery
		err  error
	)

	// 声明
	err = amq.declare(ctx, session, conf.comQueue)
	if err != nil {
		amq.Logger.Error(ctx, "Failed to declare a queue:", "error", err)
		return nil, err
	}
	err = session.Qos(conf.prefetchCount, conf.prefetchSize, conf.global)
	if err != nil {
		amq.Logger.Error(ctx, "Failed to set Qos:", "error", err)
		return nil, err
	}
	// 注册消费者
	msgs, err = session.Consume(
		conf.queueName, // queue
		conf.tag,       // 标签
		false,          // auto-ack
		false,          // exclusive
		false,          // no-local
		false,          // no-wait
		nil,            // args
	)
	if err != nil {
		amq.Logger.Error(ctx, "Failed to register a consumer:", "error", err)
		return nil, err
	}
	return msgs, nil
}

func (amq *rmqClient) handleAck(ctx context.Context, d amqp.Delivery, err error) {
	if err == nil {
		if err = d.Ack(false); err != nil {
			amq.Logger.Error(ctx, "ack error", "error", err)
		}
	} else {
		if err = d.Nack(false, true); err != nil {
			amq.Logger.Error(ctx, "nack error", "error", err)
		}
		time.Sleep(time.Second)
	}
}

func (amq *rmqClient) batchHandleAck(ctx context.Context, d amqp.Delivery, err error) {
	if err == nil {
		if err = d.Ack(true); err != nil {
			amq.Logger.Error(ctx, "ack error", "error", err)
		}
	} else {
		if err = d.Nack(true, true); err != nil {
			amq.Logger.Error(ctx, "nack error", "error", err)
		}
		time.Sleep(time.Second)
	}
}
