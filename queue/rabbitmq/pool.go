package pool

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"sync"
	"time"

	"github.com/google/uuid"

	sdkLog "github.com/huiweihuang/go-scaffold-hw/log"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	intervalTime     = time.Second * 3
	aliveSessionTime = time.Millisecond * 500
)

type IPool interface {
	Get() (*Session, error)             // get session, if non ,it will return error
	GetAliveSession() (*Session, error) // return an alive session
	Set(*Session)
	Close()
}

type connSubject struct {
	connID    string
	url       string
	connError chan *amqp.Error
	*amqp.Connection
}

type amqConnPool struct {
	LoadBalance
	Logger     sdkLog.ILogEntry
	nodes      []*connSubject
	connPerUrl int // connection num of pre url
	mux        sync.RWMutex
}

func NewAmqConnPool(log sdkLog.ILogEntry, nodes []amqp.URI, connPerUrl int) IPool {
	amqConnPool := &amqConnPool{
		Logger:     log,
		nodes:      make([]*connSubject, 0),
		connPerUrl: connPerUrl,
		mux:        sync.RWMutex{},
	}
	for i := 0; i < len(nodes)*amqConnPool.connPerUrl; i++ {
		amqConnPool.createConnSubject(nodes[i].String(), false)
	}

	if len(amqConnPool.nodes) == 0 {
		sdkLog.Error(context.Background(), "rabbit client",
			sdkLog.WithField("msg", "rabbitmq connection is empty"))
	}
	amqConnPool.LoadBalance = NewRoundRobin()
	log.Info("rabbitmq pool init success")
	fmt.Println("rabbitmq pool init success")
	return amqConnPool
}

func (amq *amqConnPool) createConnFunc(uri string, retry bool) *amqp.Connection {
	conn, err := amqp.Dial(uri)
	if err != nil {
		if retry {
			for err != nil {
				amq.Logger.Error(context.Background(), "rabbit client",
					sdkLog.WithField("uri", uri),
					sdkLog.WithField("msg", "connInit ERROR"),
					sdkLog.WithField("err", err.Error()))
				time.Sleep(intervalTime)
				conn, err = amqp.Dial(uri)
			}
		} else {
			sdkLog.Error(context.Background(), "rabbit client",
				sdkLog.WithField("msg", "connInit ERROR"),
				sdkLog.WithField("err", err.Error()))
		}
	}
	return conn
}

func (amq *amqConnPool) createConnSubject(url string, retry bool) *connSubject {
	conn := amq.createConnFunc(url, retry)
	if conn == nil {
		return nil
	}
	connSubject := &connSubject{
		connID: uuid.New().String(), connError: make(chan *amqp.Error),
		url: url, Connection: conn,
	}
	amq.nodes = append(amq.nodes, connSubject)

	// 监听关闭
	go amq.handleReConn(connSubject)
	return connSubject
}

func (amq *amqConnPool) handleReConn(conn *connSubject) {
	err := <-conn.NotifyClose(conn.connError)
	sdkLog.Error(context.Background(), "rabbit connect is close",
		sdkLog.WithField("err", fmt.Sprintf("%+v", err)))

	// 剔除掉失效连接
	amq.mux.Lock()
	var nNode []*connSubject
	for i := 0; i < len(amq.nodes)*amq.connPerUrl; i++ {
		if amq.nodes[i].connID != conn.connID {
			nNode = append(nNode, amq.nodes[i])
		}
	}
	amq.nodes = nNode
	amq.mux.Unlock()
	// 重连
	amq.createConnSubject(conn.url, true)
}

func (amq *amqConnPool) Get() (*Session, error) {
	return amq.getNode()
}

func (amq *amqConnPool) GetAliveSession() (*Session, error) {
	var (
		session *Session
		err     error
	)
	for {
		if session, err = amq.getNode(); session == nil || err != nil {
			time.Sleep(aliveSessionTime)
		} else {
			return session, nil
		}
	}
}

func (amq *amqConnPool) getNode() (*Session, error) {
	defer func() {
		if pErr := recover(); pErr != nil {
			e := errors.New(string(debug.Stack()))
			amq.Logger.Error(context.Background(), "panic", "error", e.Error())
		}
	}()
	amq.mux.RLock()
	defer amq.mux.RUnlock()
	session := &Session{
		connSubject:    &connSubject{},
		channelSubject: &channelSubject{},
	}
	if len(amq.nodes) < 1 {
		return nil, errors.New("connection is empty")
	}
	session.connSubject = amq.nodes[amq.Next(len(amq.nodes))]

	channel, err := session.connSubject.Channel()
	session.channelSubject = &channelSubject{
		channelID: uuid.New().String(),
		chError:   make(chan *amqp.Error),
		Channel:   channel,
	}

	return session, err
}

func (amq *amqConnPool) Set(session *Session) {
	_ = session.channelSubject.Close()
}

func (amq *amqConnPool) Close() {
	for i := 0; i < len(amq.nodes); i++ {
		_ = amq.nodes[i].Close()
	}
}
