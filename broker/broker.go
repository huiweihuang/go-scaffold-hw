package broker

import "context"

//Broker broker接口
type Broker interface {
	Init(...Option) error                                                                                //初始化
	Options() Options                                                                                    //获取选项
	Address() string                                                                                     //连接地址
	Connect() error                                                                                      //连接MQ
	Disconnect() error                                                                                   //断开MQ
	Publish(ctx context.Context, topic string, m *Message, opts ...PublishOption) error                  //推送消息
	Subscribe(ctx context.Context, topic string, h Handler, opts ...SubscribeOption) (Subscriber, error) //订阅消息
	String() string                                                                                      //获取当前Broker 名称
}

//Event 对订阅到的消息进行封装
type Event interface {
	Topic() string     //获取消息来源Topic
	Message() *Message //获取消息原型
	Ack() error        //Ack消息
}

//Subscriber 订阅消息
type Subscriber interface {
	Options() SubscribeOptions
	Topic() string
	Unsubscribe() error
}

//Handler 订阅收到消息后的回调函数
type Handler func(Event) error

//Message 消息结构
type Message struct {
	Header map[string]string //头部
	Body   []byte            //消息
}
