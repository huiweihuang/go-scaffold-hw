package redis

import (
	"context"
	"fmt"
	"reflect"
	"sync"

	"github.com/huiweihuang/go-scaffold-hw/storage/storagemanager"
	"github.com/huiweihuang/go-trace-sdk-hw/redistrace"
	redisV8 "github.com/go-redis/redis/v8"
	"go.opentelemetry.io/otel/attribute"
)

var redisHooks []redisV8.Hook = make([]redisV8.Hook, 0)

func RegisterHook(hook redisV8.Hook) {
	redisHooks = append(redisHooks, hook)
}

type Manager struct {
	table map[string]*redisV8.Client
	lock  *sync.RWMutex
}

func NewManager() *Manager {
	m := &Manager{}
	m.table = make(map[string]*redisV8.Client)
	m.lock = &sync.RWMutex{}
	return m
}

func init() {
	storagemanager.Register(NewManager())
}

func (m *Manager) Type() string {
	return reflect.TypeOf(Config{}).String()
}

func (m *Manager) Make(key string, option any) error {
	m.lock.Lock()
	defer m.lock.Unlock()

	conf, ok := option.(Config)
	if !ok {
		return fmt.Errorf("redis option type error")
	}

	client := redisV8.NewClient(&redisV8.Options{
		Addr:         fmt.Sprintf("%s:%d", conf.Host, conf.Port),
		Username:     conf.User,
		Password:     conf.Password,
		DB:           conf.Database,
		DialTimeout:  conf.ConnectTimeout,
		ReadTimeout:  conf.ReadTimeout,
		WriteTimeout: conf.WriteTimeout,
	})

	for _, hook := range redisHooks {
		client.AddHook(hook)
	}
	traceHook := redistrace.Hook(
		redistrace.WithDatabase(conf.Database),
		redistrace.WithKeyValue(attribute.String("db.host", conf.Host)),
		redistrace.WithMaxCmdLength(256),
	)

	client.AddHook(traceHook)
	m.table[key] = client

	return nil
}

func (m *Manager) Get(ctx context.Context, key string) (any, error) {
	m.lock.RLock()
	defer m.lock.RUnlock()

	db, ok := m.table[key]
	if !ok {
		return nil, fmt.Errorf("redis [%s] not found", key)
	}
	return db.WithContext(ctx), nil
}

func (m *Manager) Close(key string) error {
	m.lock.Lock()
	defer m.lock.Unlock()

	db, ok := m.table[key]
	if !ok {
		return fmt.Errorf("redis [%s] not found", key)
	}

	delete(m.table, key)
	if err := db.Close(); err != nil {
		return err
	}

	return nil
}

func (m *Manager) CloseAll() error {
	for s, _ := range m.table {
		if err := m.Close(s); err != nil {
			return err
		}
	}
	return nil
}
