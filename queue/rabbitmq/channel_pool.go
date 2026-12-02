package pool

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/huiweihuang/go-scaffold-hw/log"
	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

type channelSubject struct {
	channelID string
	chError   chan *amqp.Error
	*amqp.Channel
}

type Session struct {
	sessionID string
	*connSubject
	*channelSubject
}

type Node struct {
	v    *Session
	pre  *Node
	next *Node
}

type amqChannelPool struct {
	//LoadBalance
	Logger         log.ILogEntry
	head, tail     *Node
	connPool       map[string]*connSubject
	nodes          []string
	chanNumPerNode int
	//channelExpire  time.Duration
	mux    sync.Mutex
	dataCh chan struct{} // set时如果 队列是空的，就
}

func NewAmqChannelPool(log log.ILogEntry, nodes []string, chanNumPerNode int) *amqChannelPool {
	head := &Node{}
	tail := head
	amqChannelPool := &amqChannelPool{
		Logger: log,
		head:   head, tail: tail, nodes: nodes, chanNumPerNode: chanNumPerNode,
		connPool: make(map[string]*connSubject, len(nodes)),
		mux:      sync.Mutex{}, dataCh: make(chan struct{}, len(nodes)*chanNumPerNode),
	}
	for i := 0; i < len(nodes); i++ {
		amqChannelPool.createChannelPool(amqChannelPool.createConnSubject(nodes[i], false))
	}
	return amqChannelPool
}

func (amq *amqChannelPool) createConnSubject(url string, retry bool) *connSubject {
	connSubject := &connSubject{
		connID: uuid.New().String(), connError: make(chan *amqp.Error),
		url: url, Connection: amq.createConnFunc(url, retry),
	}
	amq.connPool[connSubject.connID] = connSubject
	// 监听关闭
	go amq.handleReConn(connSubject)
	return connSubject
}

func (amq *amqChannelPool) createConnFunc(uri string, retry bool) *amqp.Connection {
	conn, err := amqp.Dial(uri)
	if err != nil {
		if retry {
			for err != nil {
				amq.Logger.Error(context.Background(), "rabbit client",
					log.WithField("msg", "connInit ERROR"),
					log.WithField("err", err.Error()))
				time.Sleep(intervalTime)
				conn, err = amqp.Dial(uri)
			}
		} else {
			log.Panic(context.Background(), "rabbit client",
				log.WithField("msg", "connInit ERROR"),
				log.WithField("err", err.Error()))
		}
	}
	return conn
}

func (amq *amqChannelPool) createChannelFunc(conn *amqp.Connection, retry bool) *amqp.Channel {
	ch, err := conn.Channel()
	if err != nil {
		if retry {
			for err != nil && err != amqp.ErrClosed {
				amq.Logger.Error(context.Background(), "rabbit channel",
					log.WithField("msg", "create channel ERROR"),
					log.WithField("err", err.Error()))
				time.Sleep(intervalTime)
				ch, err = conn.Channel()
			}
		} else {
			log.Panic(context.Background(), "rabbit channel",
				log.WithField("msg", "create channel ERROR"),
				log.WithField("err", err.Error()))
		}
	}
	return ch
}

func (amq *amqChannelPool) createChannelPool(connSubject *connSubject) {
	amq.mux.Lock()
	defer amq.mux.Unlock()

	for j := 0; j < amq.chanNumPerNode; j++ {
		ch := amq.createChannelFunc(connSubject.Connection, false)
		if ch == nil {
			break
		}
		node := &Node{
			v: &Session{"", connSubject, &channelSubject{
				channelID: uuid.New().String(),
				chError:   make(chan *amqp.Error),
				Channel:   ch,
			}},
			pre:  amq.tail,
			next: nil,
		}
		amq.tail.next = node
		amq.tail = amq.tail.next
		go amq.handleReChannel(node.v)
	}
}

func (amq *amqChannelPool) handleReChannel(session *Session) {
	err := <-session.channelSubject.NotifyClose(session.channelSubject.chError)
	log.Error(context.Background(), "rabbit channel is close",
		log.WithField("err", fmt.Sprintf("%+v", err)))

	amq.mux.Lock()
	defer amq.mux.Unlock()

	// 剔除掉相同channelID的session
	for tmp := amq.head.next; tmp != nil; tmp = tmp.next {
		if tmp.v.channelID == session.channelSubject.channelID {
			tmp.pre.next = tmp.next
			if tmp.next != nil {
				tmp.next.pre = tmp.pre
			}
		}
	}
	// 此错误需要重新连接,在处理连接里已经处理
	if err == amqp.ErrClosed {
		return
	}
	ch := amq.createChannelFunc(session.connSubject.Connection, true)
	if ch == nil {
		return
	}
	// 重新创建channel
	node := &Node{
		v: &Session{"", session.connSubject, &channelSubject{
			channelID: uuid.New().String(),
			chError:   make(chan *amqp.Error),
			Channel:   ch,
		}},
		pre:  amq.tail,
		next: nil,
	}
	amq.tail.next = node
	amq.tail = amq.tail.next
	go amq.handleReChannel(node.v)
}

func (amq *amqChannelPool) handleReConn(conn *connSubject) {
	err := <-conn.NotifyClose(conn.connError)
	log.Error(context.Background(), "rabbit connect is close",
		log.WithField("err", fmt.Sprintf("%+v", err)))

	// 剔除掉相同connID的channel
	amq.mux.Lock()
	delete(amq.connPool, conn.connID)
	for tmp := amq.head.next; tmp != nil; tmp = tmp.next {
		if tmp.v.connID == conn.connID {
			tmp.pre.next = tmp.next
			if tmp.next != nil {
				tmp.next.pre = tmp.pre
			}
		}
	}
	amq.mux.Unlock()
	// 重连
	conn = amq.createConnSubject(conn.url, true)
	// 重新创建channel
	amq.createChannelPool(conn)
}

func (amq *amqChannelPool) GetNoEmpty() *Session {

	// 取出dataCh里的消息
	select {
	case <-amq.dataCh:
	default:
	}
	node := amq.getNode()
	if node != nil {
		return node
	}

	for {
		<-amq.dataCh
		node = amq.getNode()
		if node != nil {
			return node
		}
	}
}

func (amq *amqChannelPool) Get() *Session {
	return amq.getNode()
}

func (amq *amqChannelPool) getNode() *Session {
	amq.mux.Lock()
	defer amq.mux.Unlock()
	var ch *Session
	if amq.head.next != nil {
		node := amq.head.next
		amq.head.next = amq.head.next.next

		if node.v.channelID == amq.tail.v.channelID {
			amq.tail = amq.head
		} else {
			node.next.pre = amq.head
		}
		ch = node.v
	}
	return ch
}

func (amq *amqChannelPool) Set(session *Session) {
	amq.mux.Lock()
	defer func() {
		go func() { amq.dataCh <- struct{}{} }()
		amq.mux.Unlock()
	}()
	amq.tail.next = &Node{
		v:    session,
		pre:  amq.tail,
		next: nil,
	}
	amq.tail = amq.tail.next
}

func (amq *amqChannelPool) Close() {
	go func() {
		// todo 通知不再重建连接
	}()
}
