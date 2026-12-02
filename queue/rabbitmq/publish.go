package pool

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func (amq *rmqClient) Publish(ctx context.Context, exchange, routingKey string, msg []byte, pushNackFunc func(*MsgDesc), options ...OptionPublish) {
	desc := &MsgDesc{
		Msg:        msg,
		comQueue:   comQueue{exchange: exchange, routingKey: routingKey},
		retryTimes: 1, retryInterval: time.Millisecond * 100, contentType: "text/plain",
		pushNackFunc: pushNackFunc, confirm: make(chan amqp.Confirmation, 1),
		reliable: true,
	}
	for _, option := range options {
		option(desc)
	}
	desc.Ctx, desc.ctxCancel = context.WithCancel(ctx)

	defer func() {
		if pErr := recover(); pErr != nil {
			e := errors.New(string(debug.Stack()))
			amq.Logger.Error(desc.Ctx, "panic", "error", e.Error())
		}
	}()

	session, err := amq.IPool.Get()
	if err != nil {
		amq.Logger.Error(ctx, "get mq session fail", "msg", string(desc.Msg), "error", err.Error())
		desc.pushNackFunc(desc)
		return
	}
	defer amq.IPool.Set(session)

	err = amq.declare(desc.Ctx, session, desc.comQueue)
	if err != nil {
		amq.Logger.Error(ctx, "declare fail", "msg", string(desc.Msg), "error", err.Error())
		desc.pushNackFunc(desc)
		return
	}
	// 如果有死信队列配置绑定死信队列
	err = amq.declare(desc.Ctx, session, desc.comQueueDead)
	if err != nil {
		amq.Logger.Error(ctx, "declare fail", "msg", string(desc.Msg), "error", err.Error())
		desc.pushNackFunc(desc)
		return
	}

	if desc.reliable {
		// publisher confirms for this channel/connection
		if err := session.Confirm(false); err != nil {
			amq.Logger.Error(ctx, "publisher confirms not supported", "msg", string(desc.Msg))
			close(desc.confirm) // confirms not supported, simulate by always nacking
			desc.pushNackFunc(desc)
			return
		} else {
			session.NotifyPublish(desc.confirm)
		}
	}

	pendingChan := make(chan *MsgDesc, 1)
	pendingChan <- desc
	for {
		select {
		case <-desc.Ctx.Done():
			return
		case confirmed, ok := <-desc.confirm:
			if !ok {
				continue
			}
			if !confirmed.Ack {
				eMsg := fmt.Sprintf("nack message %d, body: %q", confirmed.DeliveryTag, string(msg))
				amq.Logger.Error(ctx, eMsg)
				pendingChan <- desc
			} else {
				return
			}
		case body := <-pendingChan:
			err := session.Publish(body.comQueue.exchange, body.comQueue.routingKey, false, false, amqp.Publishing{
				ContentType: body.contentType,
				Body:        body.Msg,
				Expiration:  body.expire,
			})
			// Retry failed delivery on the next session
			if err == nil && !body.reliable {
				body.ctxCancel()
			}
			if err == nil {
				continue
			}
			eMsg := fmt.Sprintf("exchange publish: %s", err)
			amq.Logger.Info(ctx, eMsg)
			if body.retryTimes > 0 {
				time.Sleep(body.retryInterval)
				body.retryTimes--
				session, _ = amq.IPool.Get()
				pendingChan <- body
			} else {
				body.pushNackFunc(body)
			}
		}
	}
}

// 返回是否存在，如果不存在后续可进行声明
func (amq *rmqClient) getAndSetDeclareStatus(ctx context.Context, exchange, routingKey, queueName string) (exist bool) {
	// 大于 5000认为有异常，打印当前数据，不进行下面的数据写入
	// 后续也不要创建队列，避免创建一些无用的绑定关系
	if len(amq.declareStatus) > 5000 {
		amq.Logger.Info(ctx, "declareStatus Len > 5000", "keys", amq.declareStatus, "len", len(amq.declareStatus))
		return true
	}

	key := buildDeclareKey(exchange, routingKey, queueName)
	amq.declareRWMux.RLock()
	_, ok := amq.declareStatus[key]
	amq.declareRWMux.RUnlock()

	if !ok {
		amq.declareRWMux.Lock()
		amq.declareStatus[key] = struct{}{}
		amq.declareRWMux.Unlock()
	}
	return ok
}

func buildDeclareKey(exchange, routingKey, queueName string) string {
	return fmt.Sprintf("%s-%s-%s", exchange, routingKey, queueName)
}

func (amq *rmqClient) declare(ctx context.Context, session *Session, desc comQueue) (err error) {
	// 如果queueName不在syncMap中，继续声明逻辑
	exist := amq.getAndSetDeclareStatus(ctx, desc.exchange, desc.routingKey, desc.queueName)
	if exist {
		return nil
	}

	// 声明exchange
	if len(desc.exchangeType) > 0 {
		err = session.ExchangeDeclare(
			desc.exchange,
			desc.exchangeType,
			true,
			false,
			false,
			false,
			nil,
		)
		if err != nil {
			return
		}
	}
	if len(desc.queueName) > 0 {
		// 提供一些参数声明一个队列，若相应的队列不存在，那就创建一个
		_, err = session.QueueDeclare(
			desc.queueName,     // 队列名
			true,               // 是否持久存在
			false,              // 是否在不用时就删掉
			false,              // 是否排外
			false,              // 是否无等待
			desc.declareConfig, // 其他参数
		)
		if err != nil {
			return
		}
	}
	if desc.needBind {
		if err = session.QueueBind(
			desc.queueName,  // name of the queue
			desc.routingKey, // bindingKey
			desc.exchange,   // sourceExchange
			false,           // noWait
			nil,             // arguments
		); err != nil {
			return
		}
	}
	return
}
