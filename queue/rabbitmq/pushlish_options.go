package pool

import (
	"strconv"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type OptionPublish func(*MsgDesc)

func WithQueueNameFunc(queueName string) OptionPublish {
	return func(config *MsgDesc) {
		config.comQueue.queueName = queueName
	}
}

func WithNeedBindFunc(needBind bool) OptionPublish {
	return func(config *MsgDesc) {
		config.comQueue.needBind = needBind
	}
}

func WithExchangeTypeFunc(exchangeType string) OptionPublish {
	return func(config *MsgDesc) {
		config.comQueue.exchangeType = exchangeType
	}
}

func WithMSGReliableFunc(reliable bool) OptionPublish {
	return func(config *MsgDesc) {
		config.reliable = reliable
	}
}

func WithMSGConfirmationFunc(confirmation chan amqp.Confirmation) OptionPublish {
	return func(config *MsgDesc) {
		config.confirm = confirmation
	}
}

func WithMSGPushNackFunc(pushNackFunc func(msg *MsgDesc)) OptionPublish {
	return func(config *MsgDesc) {
		config.pushNackFunc = pushNackFunc
	}
}

func WithContentTypeFunc(contentType string) OptionPublish {
	return func(config *MsgDesc) {
		config.contentType = contentType
	}
}

func WithMSGKey(key string) OptionPublish {
	return func(config *MsgDesc) {
		config.key = key
	}
}

func WithMSGExpire(expire time.Duration) OptionPublish {
	return func(config *MsgDesc) {
		ex := ""
		if expire > time.Duration(0) {
			ex = strconv.Itoa(int(expire / time.Millisecond))
		}
		config.expire = ex
	}
}

func WithMSGRetryInterval(retryInterval time.Duration) OptionPublish {
	return func(config *MsgDesc) {
		config.retryInterval = retryInterval
	}
}

func WithMSGRetryTimes(retryTimes int) OptionPublish {
	return func(config *MsgDesc) {
		config.retryTimes = retryTimes
	}
}

func WithMSGDeclareConfig(declareConfig amqp.Table) OptionPublish {
	return func(config *MsgDesc) {
		config.comQueue.declareConfig = declareConfig
	}
}

func WithDeadQueueNameFunc(queueName string) OptionPublish {
	return func(config *MsgDesc) {
		config.comQueueDead.queueName = queueName
	}
}

func WithDeadNeedBindFunc(needBind bool) OptionPublish {
	return func(config *MsgDesc) {
		config.comQueueDead.needBind = needBind
	}
}

func WithDeadExchangeTypeFunc(exchangeType string) OptionPublish {
	return func(config *MsgDesc) {
		config.comQueueDead.exchangeType = exchangeType
	}
}

func WithDeadExchangeFunc(exchange string) OptionPublish {
	return func(config *MsgDesc) {
		config.comQueueDead.exchange = exchange
	}
}

func WithDeadRoutingKeyFunc(routingKey string) OptionPublish {
	return func(config *MsgDesc) {
		config.comQueueDead.routingKey = routingKey
	}
}
