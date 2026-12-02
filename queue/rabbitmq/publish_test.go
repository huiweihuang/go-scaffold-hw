package pool

import (
	"context"
	"fmt"
	"testing"

	skdLog "github.com/huiweihuang/go-scaffold-hw/log"
	"github.com/huiweihuang/go-scaffold-hw/utils"

	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	ctx          = utils.GetContext(context.Background(), "")
	testLogger   = skdLog.WithContext(ctx)
	exchange     = "test_exchange_1234"
	exchangeType = amqp.ExchangeFanout
	routingKey   = "test1234"
	queueName    = "lualualua"
)

func TestRmqClient_Publish(t *testing.T) {
	nodes := []amqp.URI{
		amqp.URI{
			Scheme: "amqp", Host: "localhost", Port: 5672,
			Username: "guest", Password: "guest", Vhost: "/",
		},
	}
	aPool := NewAmqConnPool(testLogger, nodes, 1)
	client := NewRMQClient(aPool, testLogger)
	for i := 0; i < 10; i++ {
		client.Publish(context.Background(), exchange, routingKey, []byte(fmt.Sprintf("hello world %d", i)),
			func(desc *MsgDesc) { t.Log(*desc) },
			WithExchangeTypeFunc(exchangeType),
			WithNeedBindFunc(true),
			WithQueueNameFunc(queueName),
			WithMSGReliableFunc(false),
		)
	}
}

// 测试mq断线重连: 集群全部崩掉;集群部分崩掉;
func TestRmqClient_Publish_Consumer(t *testing.T) {
	// nodes := []amqp.URI{
	//	amqp.URI{
	//		Scheme: "amqp", Host: "localhost", Port: 5672,
	//		Username: "guest", Password: "guest", Vhost: "/",
	//	},
	//	amqp.URI{
	//		Scheme: "amqp", Host: "localhost", Port: 5673,
	//		Username: "guest", Password: "guest", Vhost: "/",
	//	},
	//	amqp.URI{
	//		Scheme: "amqp", Host: "localhost", Port: 5674,
	//		Username: "guest", Password: "guest", Vhost: "/",
	//	},
	// }
	// aPool := NewAmqConnPool(*testLogger, nodes, 1)
	// client := NewRMQClient(aPool, *testLogger)
	// go func() {
	//	for i := 0; i < 1000; i++ {
	//		client.Publish(context.Background(), exchange, routingKey, []byte(fmt.Sprintf("hello world %d", i)),
	//			func(desc *MsgDesc) { t.Log(*desc) },
	//			WithExchangeTypeFunc(exchangeType),
	//			WithNeedBindFunc(true),
	//			WithQueueNameFunc(queueName),
	//			WithMSGReliableFunc(false),
	//		)
	//		time.Sleep(time.Second * 3)
	//	}
	// }()
	//
	// go func() {
	//	client.Consumer(context.Background(), exchange, queueName, func(ctx context.Context, delivery amqp.Delivery) error {
	//		fmt.Println(string(delivery.Body))
	//		return nil
	//	},
	//		WithExchangeType(exchangeType),
	//		WithRoutingKey(routingKey),
	//		WithNeedBind(true),
	//		WithConsumerTag("consumer.test.tag1"),
	//	)
	// }()
	//
	// go func() {
	//	client.Consumer(context.Background(), exchange, queueName, func(ctx context.Context, delivery amqp.Delivery) error {
	//		fmt.Println(string(delivery.Body))
	//		return nil
	//	},
	//		WithExchangeType(exchangeType),
	//		WithRoutingKey(routingKey),
	//		WithNeedBind(true),
	//		WithConsumerTag("consumer.test.tag2"),
	//	)
	// }()
	//
	// go func() {
	//	client.Consumer(context.Background(), exchange, queueName, func(ctx context.Context, delivery amqp.Delivery) error {
	//		fmt.Println(string(delivery.Body))
	//		return nil
	//	},
	//		WithExchangeType(exchangeType),
	//		WithRoutingKey(routingKey),
	//		WithNeedBind(true),
	//		WithConsumerTag("consumer.test.tag3"),
	//	)
	// }()
	//
	// select {}
}
