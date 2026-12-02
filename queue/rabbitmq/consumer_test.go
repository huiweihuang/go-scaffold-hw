package pool

import (
	"context"
	"fmt"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"
)

func TestRmqClient_consumer(t *testing.T) {
	nodes := []amqp.URI{
		amqp.URI{
			Scheme: "amqp", Host: "localhost", Port: 5672,
			Username: "guest", Password: "guest", Vhost: "/",
		},
	}
	aPool := NewAmqConnPool(testLogger, nodes, 1)
	client := NewRMQClient(aPool, testLogger)
	go func() {
		err := client.Consumer(context.Background(), exchange, queueName, func(ctx context.Context, delivery amqp.Delivery) error {
			fmt.Println(string(delivery.Body))
			return nil
		},
			WithExchangeType(exchangeType),
			WithRoutingKey(routingKey),
			WithNeedBind(true),
			WithConsumerTag("consumer.test.tag"),
			WithPrefetchCount(10),
		)

		assert.NoError(t, err)
	}()

	time.Sleep(time.Second)
}
