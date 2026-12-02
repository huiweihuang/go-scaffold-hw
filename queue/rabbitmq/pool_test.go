package pool

import (
	"testing"

	amqp "github.com/rabbitmq/amqp091-go"
)

func TestNewAmqConnPool(t *testing.T) {
	nodes := []amqp.URI{
		amqp.URI{
			Scheme: "amqp", Host: "localhost", Port: 5672,
			Username: "guest", Password: "guest", Vhost: "/",
		},
	}
	aPool := NewAmqConnPool(testLogger, nodes, 1)

	// close connect
	for i := 0; i < 1; i++ {
		t.Log("connect", i)
		session, err := aPool.Get()
		if err != nil {
			t.Error(err)
		}
		aPool.Set(session)
	}
	t.Log("doneChan")
}
